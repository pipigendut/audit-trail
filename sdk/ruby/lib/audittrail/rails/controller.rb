require "active_support/concern"

module Audittrail
  module Rails
    module Controller
      extend ActiveSupport::Concern

      def audittrail_track(action:, resource_type:, resource_id:, source_database: nil, field_changes: nil, metadata: {})
        Audit.track(
          action: action,
          resource_type: resource_type,
          resource_id: resource_id,
          source_database: source_database,
          actor: request.env["audittrail.actor"],
          field_changes: field_changes,
          metadata: request.env.fetch("audittrail.metadata", {}).merge(metadata || {})
        )
      end
    end
  end
end
