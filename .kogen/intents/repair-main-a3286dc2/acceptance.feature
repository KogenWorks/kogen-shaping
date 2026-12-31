Feature: make check outlasts Go's default test timeout
  This feature runs the real make check with stand-ins for go and gofmt that record their calls.

  Scenario: make check gives the Go tests 40 minutes
    Given repair-main-a3286dc2: stand-ins for go and gofmt that record their calls
    When repair-main-a3286dc2: make check runs
    Then repair-main-a3286dc2: make check ran go with "build ./...", "vet ./..." and "test -timeout 40m ./..."
    And repair-main-a3286dc2: the go test call had GOFLAGS "-trimpath"
