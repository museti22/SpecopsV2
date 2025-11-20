@template
id: test-template
name: Test Template
description: A test template for unit testing
category: testing
tags: test, unit-test, sample

@variables
project_name: Name of the project
author: Author name
version: Initial version number

@stack
- Language: Go 1.25.4
- Framework: Test Framework

@structure

# main.go
```go
package main

import "fmt"

func main() {
    fmt.Println("Hello from {{project_name}}")
    fmt.Println("Author: {{author}}")
    fmt.Println("Version: {{version}}")
}
```

# README.md
```markdown
# {{project_name}}

A test project created by {{author}}.

## Version

{{version}}

## Usage

```bash
go run main.go
```
```

# config.yaml
```yaml
project:
  name: {{project_name}}
  author: {{author}}
  version: {{version}}

settings:
  debug: true
  port: 8080
```

@setup_instructions
1. Install Go 1.25.4
2. Run `go mod init {{project_name}}`
3. Run `go run main.go`

@success_criteria
- All files generated successfully
- Variables replaced correctly
- Project compiles and runs
