Gem::Specification.new do |spec|
  spec.name = "audittrail"
  spec.version = File.read(File.expand_path("VERSION", __dir__)).strip
  spec.authors = ["Audittrail"]
  spec.summary = "Framework-agnostic Audittrail Ruby SDK"
  spec.description = "Queue, worker, retry, diff, and pluggable driver SDK for audit trail events."
  spec.homepage = "https://github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail"
  spec.license = "MIT"
  spec.required_ruby_version = ">= 3.1.2"

  spec.files = Dir["lib/audittrail.rb", "lib/audittrail/**/*.rb"]
  spec.require_paths = ["lib"]
end
