module Audittrail
  module Rails
    class Middleware
      def initialize(app)
        @app = app
      end

      def call(env)
        request = ActionDispatch::Request.new(env)
        env["audittrail.actor"] = resolve_actor(request)
        env["audittrail.metadata"] = request_metadata(request)
        @app.call(env)
      end

      private

      def resolve_actor(request)
        resolver = Audittrail::Rails.configuration.actor_resolver
        resolver && resolver.call(request)
      end

      def request_metadata(request)
        config = Audittrail::Rails.configuration
        metadata = {
          ip: request.remote_ip,
          user_agent: request.user_agent,
          browser: browser_from_user_agent(request.user_agent),
          device: device_from_user_agent(request.user_agent),
          method: request.request_method,
          path: request.path
        }

        request_id = request.get_header("HTTP_#{config.request_id_header.tr('-', '_').upcase}")
        metadata[:request_id] = request_id if request_id

        extra = config.metadata_resolver && config.metadata_resolver.call(request)
        metadata.merge!(extra) if extra

        config.metadata_cookie_keys.each do |key|
          value = request.cookies[key]
          metadata["cookie_#{key}"] = value if value && !value.empty?
        end
        metadata
      end

      def browser_from_user_agent(user_agent)
        ua = user_agent.to_s.downcase
        return "edge" if ua.include?("edg/") || ua.include?("edge/")
        return "opera" if ua.include?("opr/") || ua.include?("opera")
        return "firefox" if ua.include?("firefox/")
        return "chrome" if ua.include?("chrome/") && !ua.include?("edg/")
        return "safari" if ua.include?("safari/") && !ua.include?("chrome/")
        return "internet_explorer" if ua.include?("msie") || ua.include?("trident/")

        "unknown"
      end

      def device_from_user_agent(user_agent)
        ua = user_agent.to_s.downcase
        return "tablet" if ua.include?("ipad") || ua.include?("tablet")
        return "mobile" if ua.include?("iphone") || ua.include?("android") || ua.include?("mobile")

        "desktop"
      end
    end
  end
end
