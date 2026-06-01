require "json"
require "openssl"
require "socket"
require "thread"
require "uri"

module Audittrail
  module Queue
    class Redis
      def initialize(url:, key:, capacity:)
        @uri = URI.parse(url)
        @key = key
        @capacity = capacity
        @closed = false
        @mutex = Mutex.new
      end

      def enqueue(event)
        with_open_connection do |conn|
          script = <<~LUA
            local len = redis.call("RPUSH", KEYS[1], ARGV[1])
            if len > tonumber(ARGV[2]) then
              redis.call("RPOP", KEYS[1])
              return 0
            end
            return len
          LUA
          len = conn.call("EVAL", script, 1, @key, JSON.dump(event), @capacity.to_s).to_i
          if len.zero?
            raise FullError
          end
        end
        true
      end

      def dequeue(batch_size)
        return [] if closed?

        items = []
        with_open_connection do |conn|
          batch_size.times do
            raw = conn.call("LPOP", @key)
            break if raw.nil?

            items << JSON.parse(raw, symbolize_names: true)
          end
        end
        items
      end

      def close
        @mutex.synchronize { @closed = true }
      end

      def length
        with_open_connection { |conn| conn.call("LLEN", @key).to_i }
      end

      private

      def closed?
        @mutex.synchronize { @closed }
      end

      def with_open_connection
        raise ClosedError if closed?

        connection = client
        @mutex.synchronize do
          raise ClosedError if @closed
          yield(connection)
        end
      ensure
        connection&.close
      end

      def client
        Client.new(@uri)
      end

      class Client
        def initialize(uri)
          @uri = uri
          @socket = nil
        end

        def call(*args)
          ensure_socket
          @socket.write(command(*args))
          parse_response
        end

        def close
          @socket&.close
        end

        private

        def ensure_socket
          return if @socket

          tcp = TCPSocket.new(@uri.host, @uri.port || 6379)
          if @uri.scheme == "rediss"
            context = OpenSSL::SSL::SSLContext.new
            ssl = OpenSSL::SSL::SSLSocket.new(tcp, context)
            ssl.sync_close = true
            ssl.connect
            @socket = ssl
          else
            tcp.sync = true
            @socket = tcp
          end
        end

        def command(*args)
          parts = args.flatten.map(&:to_s)
          out = +"*#{parts.length}\r\n"
          parts.each do |part|
            out << "$#{part.bytesize}\r\n"
            out << part
            out << "\r\n"
          end
          out
        end

        def parse_response
          type = @socket.read(1)
          raise IOError, "redis connection closed" if type.nil?

          case type
          when "+"
            read_line
          when "-"
            raise RuntimeError, read_line
          when ":"
            read_line.to_i
          when "$"
            len = read_line.to_i
            return nil if len == -1

            data = @socket.read(len)
            @socket.read(2)
            data
          when "*"
            count = read_line.to_i
            return nil if count == -1

            Array.new(count) { parse_response }
          else
            raise RuntimeError, "unexpected redis response type=#{type.inspect}"
          end
        end

        def read_line
          @socket.gets("\r\n").tap do |line|
            raise IOError, "redis connection closed" if line.nil?
          end.chomp("\r\n")
        end
      end
    end
  end
end
