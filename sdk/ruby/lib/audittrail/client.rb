module Audittrail
  class Client
    def initialize(configuration)
      @configuration = configuration
      @queue = build_queue(configuration)
      @driver = configuration.driver || Audittrail::Driver::Noop.new
      @pool = Audittrail::Worker::Pool.new(
        queue: @queue,
        driver: @driver,
        worker_count: configuration.worker_count,
        batch_size: configuration.batch_size,
        poll_interval: configuration.poll_interval,
        retry_policy: Audittrail::Worker::RetryPolicy.new(
          max_attempts: configuration.max_attempts,
          base_delay: configuration.base_delay,
          max_delay: configuration.max_delay,
          multiplier: configuration.multiplier
        ),
        on_error: configuration.on_error
      )
    end

    def build_queue(configuration)
      if configuration.redis_url && !configuration.redis_url.empty?
        Audittrail::Queue::Redis.new(
          url: configuration.redis_url,
          key: configuration.redis_key,
          capacity: configuration.queue_capacity
        )
      else
        Audittrail::Queue::Memory.new(capacity: configuration.queue_capacity)
      end
    end

    def start
      @pool.start
    end

    def shutdown
      @pool.shutdown
      @queue.close
      @driver.close if @driver.respond_to?(:close)
    end

    def track(action:, resource_type:, resource_id:, source_database: nil, before: nil, after: nil, actor: nil, field_changes: nil, metadata: nil, created_at: nil, updated_at: nil)
      return false unless @configuration.enabled
      raise ArgumentError, "source_database is required" if source_database.nil? || source_database.to_s.empty?

      computed_changes = field_changes || Audittrail::Core::Diff.call(before, after)
      event = Audittrail::Core::Event.new(
        action: action,
        resource_type: resource_type,
        resource_id: resource_id,
        source_database: source_database,
        actor: actor,
        field_changes: computed_changes,
        metadata: metadata,
        created_at: created_at,
        updated_at: updated_at
      ).payload

      @queue.enqueue(event)
      true
    rescue Audittrail::Queue::FullError, Audittrail::Queue::ClosedError => e
      @configuration.on_drop&.call(event, e) if defined?(event)
      false
    end

    def mutation(action:, model:, source_database: nil, actor: nil, metadata: nil)
      before = model.attributes
      result = yield
      after = model.respond_to?(:reload) ? model.reload.attributes : model.attributes

      track(
        action: action,
        resource_type: model.class.name,
        resource_id: model.id,
        source_database: source_database,
        before: before,
        after: after,
        actor: actor,
        metadata: metadata
      )
      result
    end
  end
end
