module Audittrail
  module Worker
    class Pool
      def initialize(queue:, driver:, worker_count:, batch_size:, poll_interval:, retry_policy:, on_error: nil)
        @queue = queue
        @driver = driver
        @worker_count = worker_count
        @batch_size = batch_size
        @poll_interval = poll_interval
        @retry_policy = retry_policy
        @on_error = on_error
        @threads = []
        @running = false
      end

      def start
        return if @running

        @running = true
        @threads = Array.new(@worker_count) do
          Thread.new { run }
        end
      end

      def shutdown
        @running = false
        @threads.each(&:join)
        flush
      end

      private

      def run
        while @running
          batch = @queue.dequeue(@batch_size)
          if batch.empty?
            sleep(@poll_interval)
            next
          end
          save(batch)
        end
      end

      def flush
        loop do
          batch = @queue.dequeue(@batch_size)
          break if batch.empty?

          save(batch)
        end
      end

      def save(batch)
        @retry_policy.call { @driver.save(batch) }
      rescue StandardError => e
        @on_error&.call(batch, e)
      end
    end
  end
end
