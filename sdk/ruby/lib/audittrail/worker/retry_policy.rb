module Audittrail
  module Worker
    class RetryPolicy
      def initialize(max_attempts:, base_delay:, max_delay:, multiplier:)
        @max_attempts = max_attempts
        @base_delay = base_delay
        @max_delay = max_delay
        @multiplier = multiplier
      end

      def call
        delay = @base_delay
        attempt = 1

        begin
          return yield
        rescue StandardError
          raise if attempt >= @max_attempts

          sleep(delay + rand * delay * 0.5)
          delay = [delay * @multiplier, @max_delay].min
          attempt += 1
          retry
        end
      end
    end
  end
end
