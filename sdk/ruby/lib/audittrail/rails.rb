require "audittrail"
require "audittrail/driver/active_record"
require "audittrail/rails/configuration"
require "audittrail/rails/middleware"
require "audittrail/rails/controller"
require "audittrail/rails/railtie" if defined?(::Rails::Railtie)

module Audittrail
  module Rails
    VERSION = Audittrail::VERSION

    class << self
      attr_writer :configuration

      def configuration
        @configuration ||= Configuration.new
      end

      def configure
        yield(configuration)
        Audit.configure do |config|
          config.driver = configuration.driver || build_driver
          config.queue_capacity = configuration.queue_capacity
          config.redis_url = configuration.redis_url
          config.redis_key = configuration.redis_key
          config.database_url = configuration.database_url
          config.log_table = configuration.log_table
          config.worker_count = configuration.worker_count
          config.batch_size = configuration.batch_size
          config.poll_interval = configuration.poll_interval
          config.max_attempts = configuration.max_attempts
          config.base_delay = configuration.base_delay
          config.max_delay = configuration.max_delay
          config.multiplier = configuration.multiplier
          config.enabled = configuration.enabled
          config.on_error = configuration.on_error
          config.on_drop = configuration.on_drop
          config.actor_resolver = configuration.actor_resolver
          config.metadata_resolver = configuration.metadata_resolver
        end
      end

      def client
        Audit.client
      end

      private

      def build_driver
        if configuration.database_url && !configuration.database_url.empty?
          return Audittrail::Driver::ActiveRecord.new(table_name: configuration.log_table)
        end
      end
    end
  end
end
