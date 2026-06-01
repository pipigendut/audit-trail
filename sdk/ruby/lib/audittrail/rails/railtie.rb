module Audittrail
  module Rails
    class Railtie < ::Rails::Railtie
      initializer "audittrail.middleware" do |app|
        app.middleware.use Audittrail::Rails::Middleware
      end

      initializer "audittrail.controller" do
        ActiveSupport.on_load(:action_controller) do
          include Audittrail::Rails::Controller
        end
      end
    end
  end
end
