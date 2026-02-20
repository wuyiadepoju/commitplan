# CommitPlan

A Go package for managing atomic database transaction plans, specifically designed for Google Cloud Spanner.

## Features

- **Plan**: Wraps a collection of Spanner mutations for atomic commits
- **Committer**: Interface and implementation for executing transaction plans
- **SpannerCommitter**: Concrete implementation for Spanner databases

## Installation

```bash
go get github.com/wuyiadepoju/commitplan
```

## Usage

```go
package main

import (
    "context"
    "github.com/wuyiadepoju/commitplan"
    "cloud.google.com/go/spanner"
)

func main() {
    ctx := context.Background()
    client, _ := spanner.NewClient(ctx, "projects/.../databases/...")
    
    // Create a new plan
    plan := commitplan.NewPlan()
    
    // Add mutations
    plan.Add(spanner.Insert("users", []string{"id", "name"}, []interface{}{"1", "John"}))
    plan.Add(spanner.Update("users", []string{"id", "name"}, []interface{}{"1", "Jane"}))
    
    // Create committer and apply
    committer := commitplan.NewSpannerCommitter(client)
    if err := committer.Apply(ctx, plan); err != nil {
        // handle error
    }
}
```

## License

MIT
# commitplan
