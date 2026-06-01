module Audittrail
  module Core
    class Diff
      def self.call(before, after)
        before_hash = normalize(before)
        after_hash = normalize(after)
        keys = before_hash.keys | after_hash.keys

        keys.each_with_object({}) do |key, changes|
          old_value = before_hash[key]
          new_value = after_hash[key]
          changes[key] = { from: old_value, to: new_value } unless old_value == new_value
        end
      end

      def self.normalize(value)
        return {} if value.nil?
        return stringify_keys(value) if value.respond_to?(:to_hash)
        return stringify_keys(value.attributes) if value.respond_to?(:attributes)

        raise ArgumentError, "audittrail diff requires Hash-like object"
      end

      def self.stringify_keys(hash)
        hash.to_hash.each_with_object({}) do |(key, value), out|
          out[key.to_s] = value
        end
      end
    end
  end
end
