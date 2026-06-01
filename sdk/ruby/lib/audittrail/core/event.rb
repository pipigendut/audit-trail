require "securerandom"
require "time"

module Audittrail
  module Core
    class Event
      attr_reader :payload

      def initialize(action:, resource_type:, resource_id:, source_database: nil, actor: nil, field_changes: nil, metadata: nil, created_at: nil, updated_at: nil)
        raise ArgumentError, "source_database is required" if source_database.nil? || source_database.to_s.empty?

        created_time = created_at || Time.now.utc
        updated_time = updated_at || created_time

        @payload = {
          id: SecureRandom.uuid,
          action: action,
          resource_type: resource_type,
          resource_id: resource_id.to_s,
          source_database: source_database,
          actor_id: actor && actor[:id],
          actor_type: actor && actor[:type],
          field_changes: field_changes || {},
          metadata: metadata || {},
          created_at: created_time.iso8601,
          updated_at: updated_time.iso8601
        }.compact
      end
    end
  end
end
