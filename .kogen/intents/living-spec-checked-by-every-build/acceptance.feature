Feature: Living behavioral specification checked by every build
  This feature verifies that the living behavioral specification under spec/ is present and passes offline, and that .kogen/project.yaml registers the spec check.

  Scenario: Living spec script runs offline
    Given living-spec-checked-by-every-build: the repository checkout is ready
    Then living-spec-checked-by-every-build: the shell check succeeds:
      """
      test -x spec/check.sh && sh spec/check.sh
      """

  Scenario: Living spec layout, prose, scenarios, and model traces are present
    Given living-spec-checked-by-every-build: the repository checkout is ready
    Then living-spec-checked-by-every-build: the shell check succeeds:
      """
      test -f spec/model/approval.qnt && ls spec/model/traces/*.itf.json
      """
    And living-spec-checked-by-every-build: the shell check succeeds:
      """
      test "$(cat spec/features/*.feature | grep -c '^  Scenario:')" -eq 55
      """
    And living-spec-checked-by-every-build: the shell check succeeds:
      """
      test "$(ls spec/prose/*.md | wc -l)" -eq 7
      """
    And living-spec-checked-by-every-build: the file "spec/README.md" exists
    And living-spec-checked-by-every-build: the spec features contain all 54 required scenario IDs

  Scenario: Project configuration registers the spec check
    Given living-spec-checked-by-every-build: the repository checkout is ready
    Then living-spec-checked-by-every-build: the shell check succeeds:
      """
      grep -A1 'name: spec' .kogen/project.yaml | grep -q "run: 'sh spec/check.sh'"
      """
