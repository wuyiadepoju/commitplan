# commitplan

A Go package for managing atomic transaction plans with Google Cloud Spanner.

## Overview

`commitplan` provides a simple abstraction for grouping Spanner mutations into atomic transaction plans. This is particularly useful for implementing patterns like the "Golden Mutation Pattern" where you need to ensure multiple mutations (e.g., entity updates and outbox events) are committed atomically.

## Features

- **Plan**: A collection of Spanner mutations that can be committed atomically
- **Committer**: An interface and implementation for applying plans to Spanner
- **Simple API**: Easy to use and integrate into existing codebases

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
    spannerdriver "github.com/wuyiadepoju/commitplan/drivers/spanner"
    "cloud.google.com/go/spanner"
)

func main() {
    ctx := context.Background()
    client, _ := spanner.NewClient(ctx, "projects/test/instances/test/databases/test")
    
    // Create a new plan
    plan := commitplan.NewPlan()
    
    // Add mutations to the plan
    plan.Add(spanner.Insert("products", []string{"id", "name"}, []interface{}{"1", "Product 1"}))
    plan.Add(spanner.Insert("outbox_events", []string{"id", "event_name"}, []interface{}{"1", "ProductCreated"}))
    
    // Create a committer and apply the plan
    committer := spannerdriver.NewCommitter(client)
    if err := committer.Apply(ctx, plan); err != nil {
        // Handle error
    }
}
```

## Components

### Plan

The `Plan` struct wraps a collection of Spanner mutations:

```go
plan := commitplan.NewPlan()
plan.Add(mutation1)
plan.Add(mutation2)
mutations := plan.Mutations() // Returns all mutations
```

### Committer

The `Committer` interface is defined in the root package, with driver-specific implementations in subpackages:

```go
import (
    "github.com/wuyiadepoju/commitplan"
    spannerdriver "github.com/wuyiadepoju/commitplan/drivers/spanner"
)

committer := spannerdriver.NewCommitter(spannerClient)
err := committer.Apply(ctx, plan)
```

## License

MIT
