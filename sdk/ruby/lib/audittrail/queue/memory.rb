require "thread"

module Audittrail
  module Queue
    class FullError < StandardError; end
    class ClosedError < StandardError; end

    class Memory
      def initialize(capacity:)
        @capacity = capacity
        @items = []
        @mutex = Mutex.new
        @closed = false
      end

      def enqueue(event)
        @mutex.synchronize do
          raise ClosedError if @closed
          raise FullError if @items.length >= @capacity

          @items << event
        end
        true
      end

      def dequeue(batch_size)
        @mutex.synchronize do
          @items.shift(batch_size)
        end
      end

      def close
        @mutex.synchronize { @closed = true }
      end

      def length
        @mutex.synchronize { @items.length }
      end
    end
  end
end
