module Audittrail
  module Core
    class Configuration
      attr_accessor :driver,
                    :queue_capacity,
                    :redis_url,
                    :redis_key,
                    :database_url,
                    :log_table,
                    :worker_count,
                    :batch_size,
                    :poll_interval,
                    :max_attempts,
                    :base_delay,
                    :max_delay,
                    :multiplier,
                    :enabled,
                    :on_error,
                    :on_drop,
                    :actor_resolver,
                    :metadata_resolver

      def initialize
        @driver = nil
        @queue_capacity = 10_000
        @redis_url = nil
        @redis_key = "audittrail:queue"
        @database_url = nil
        @log_table = "audit_logs"
        @worker_count = 2
        @batch_size = 50
        @poll_interval = 0.2
        @max_attempts = 5
        @base_delay = 0.1
        @max_delay = 10.0
        @multiplier = 2.0
        @enabled = true
        @on_error = nil
        @on_drop = nil
        @actor_resolver = nil
        @metadata_resolver = nil
      end
    end
  end
end
