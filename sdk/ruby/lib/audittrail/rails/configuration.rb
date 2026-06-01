require "audittrail"

module Audittrail
  module Rails
    class Configuration < Audittrail::Core::Configuration
      attr_accessor :redis_url,
                    :redis_key,
                    :database_url,
                    :log_table,
                    :metadata_cookie_keys,
                    :request_id_header,
                    :logger

      def initialize
        super
        @redis_url = ENV["AUDITTRAIL_REDIS_URL"]
        @redis_key = ENV["AUDITTRAIL_REDIS_KEY"] || "audittrail:queue"
        @database_url = ENV["AUDITTRAIL_DATABASE_URL"]
        @log_table = ENV["AUDITTRAIL_LOG_TABLE"] || "audit_logs"
        @metadata_cookie_keys = env_list("AUDITTRAIL_METADATA_COOKIE_KEYS")
        @request_id_header = "X-Request-ID"
        @logger = nil
      end

      private

      def env_list(name)
        value = ENV[name].to_s
        return [] if value.empty?

        value.split(",").map(&:strip).reject(&:empty?)
      end
    end
  end
end
