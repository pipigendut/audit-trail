Gem::Specification.new do |spec|
  spec.name = "audittrail-rails"
  spec.version = File.read(File.expand_path("VERSION", __dir__)).strip
  spec.authors = ["Audittrail"]
  spec.summary = "Audittrail SDK integration for Rails"
  spec.description = "Rails middleware and client for sending audit trail events."
  spec.homepage = "https://github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail"
  spec.license = "MIT"
  spec.required_ruby_version = ">= 3.1.2"

  spec.files = Dir["lib/**/*.rb"]
  spec.require_paths = ["lib"]

  spec.add_dependency "rails", ">= 6.1", "< 9.0"
  spec.add_dependency "audittrail", "~> 0.1"
end
