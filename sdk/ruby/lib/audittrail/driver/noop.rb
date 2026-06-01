module Audittrail
  module Driver
    class Noop
      def save(_events)
        true
      end

      def close
        true
      end
    end
  end
end
