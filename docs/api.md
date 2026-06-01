# Public API Recommendation

## Go

Requires Go `1.22.0` or newer.

Install:

```sh
go get github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go
```

Explicit track:

```go
audit.Track(ctx, audit.Event{
	Action:         "member.updated",
	ResourceType:   "member",
	ResourceID:     member.ID,
	SourceDatabase: "primary",
	Before:         before,
	After:          after,
})
```

Client-oriented setup:

```go
client := audit.New(audit.Config{
	Driver: driver.NewNoopDriver(),
})
client.Start(ctx)
defer client.Close()
```

Mutation wrapper:

```go
err := client.Mutation(ctx, audit.MutationConfig{
	Action:       "member.updated",
	ResourceType: "member",
	ResourceID:   id,
	SourceDatabase: "primary",
	Fetcher: func(ctx context.Context) (any, any, error) {
		return before, after, nil
	},
}, func() error {
	return repo.Update(id, req)
})
```

GORM helper:

```go
err := auditgorm.Mutation(ctx, client, db, auditgorm.MutationConfig{
	Action:       "member.updated",
	ResourceType: "member",
	Table:        "members",
	ID:           id,
	SourceDatabase: "primary",
}, func(tx *gorm.DB) error {
	return tx.Table("members").Where("id = ?", id).Updates(req).Error
})
```

The GORM package is optional. Core audit logic does not depend on GORM.

## Rails

Requires Ruby `3.1.2` or newer.

Install:

```ruby
gem "audittrail-rails", path: "sdk/ruby"
```

Explicit track:

```ruby
Audit.track(
  action: "member.updated",
  resource_type: "member",
  resource_id: member.id,
  source_database: "primary",
  before: before.attributes,
  after: after.attributes
)
```

Mutation wrapper:

```ruby
Audit.mutation(action: "member.updated", model: member, source_database: "primary") do
  member.update!(email: params[:email])
end
```

## Naming

Use business actions:

```text
member.created
member.updated
member.deleted
invoice.approved
role.assigned
```

Prefer business `resource_type` names over table names when they differ.
