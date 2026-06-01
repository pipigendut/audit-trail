require "minitest/autorun"
require "audittrail"

class RecordingDriver
  attr_reader :events

  def initialize
    @events = []
  end

  def save(events)
    @events.concat(events)
  end

  def close; end
end

class AudittrailTest < Minitest::Test
  def test_track_includes_source_database
    driver = RecordingDriver.new
    config = Audittrail::Core::Configuration.new
    config.driver = driver
    client = Audittrail::Client.new(config)

    client.track(
      action: "member.updated",
      resource_type: "member",
      resource_id: "123",
      source_database: "primary",
      before: { email: "old@mail.com" },
      after: { email: "new@mail.com" }
    )
    client.shutdown

    assert_equal 1, driver.events.length
    assert_equal "primary", driver.events.first[:source_database]
    assert_equal driver.events.first[:created_at], driver.events.first[:updated_at]
    assert_equal({ from: "old@mail.com", to: "new@mail.com" }, driver.events.first[:field_changes]["email"])
  end

  def test_track_requires_source_database
    config = Audittrail::Core::Configuration.new
    client = Audittrail::Client.new(config)

    error = assert_raises(ArgumentError) do
      client.track(
        action: "member.updated",
        resource_type: "member",
        resource_id: "123",
        before: {},
        after: {}
      )
    end

    assert_equal "source_database is required", error.message
  end
end
