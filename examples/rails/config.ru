require "audittrail/rails"

Audittrail::Rails.configure do |config|
  config.endpoint = ENV["AUDITTRAIL_ENDPOINT"]
  config.api_key = ENV["AUDITTRAIL_API_KEY"]
end
