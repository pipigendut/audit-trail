require "active_record"
require "json"

module Audittrail
  module Driver
    class ActiveRecord
      def initialize(table_name: "audit_logs")
        @table_name = table_name
      end

      def save(events)
        rows = events.map { |event| serialize(event) }
        ActiveRecord::Base.connection_pool.with_connection do
          model.insert_all(rows) unless rows.empty?
        end
        true
      end

      def close
        true
      end

      private

      def serialize(event)
        {
          id: event[:id],
          action: event[:action],
          resource_type: event[:resource_type],
          resource_id: event[:resource_id],
          source_database: event[:source_database],
          actor_id: event[:actor_id],
          actor_type: event[:actor_type],
          field_changes: event[:field_changes] || {},
          metadata: event[:metadata] || {},
          created_at: parse_time(event[:created_at]),
          updated_at: parse_time(event[:updated_at])
        }.compact
      end

      def parse_time(value)
        return value if value.is_a?(Time)

        Time.iso8601(value.to_s)
      end

      def model
        @model ||= Class.new(ActiveRecord::Base).tap do |klass|
          klass.table_name = @table_name
          klass.inheritance_column = :_type_disabled
        end
      end
    end
  end
end
