require "audittrail/version"
require "audittrail/core/configuration"
require "audittrail/core/diff"
require "audittrail/core/event"
require "audittrail/queue/memory"
require "audittrail/queue/redis"
require "audittrail/worker/retry_policy"
require "audittrail/worker/pool"
require "audittrail/driver/noop"
require "audittrail/client"

module Audit
  class << self
    attr_writer :configuration

    def configuration
      @configuration ||= Audittrail::Core::Configuration.new
    end

    def configure
      yield(configuration)
      @client = nil
    end

    def client
      @client ||= Audittrail::Client.new(configuration)
    end

    def start
      client.start
    end

    def shutdown
      client.shutdown
    end

    def track(**attrs)
      client.track(**attrs)
    end

    def mutation(**attrs, &block)
      client.mutation(**attrs, &block)
    end
  end
end

module Audittrail
  def self.configure(&block)
    Audit.configure(&block)
  end

  def self.track(**attrs)
    Audit.track(**attrs)
  end

  def self.mutation(**attrs, &block)
    Audit.mutation(**attrs, &block)
  end
end
