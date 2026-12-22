Feature: The static base run keeps replaced files
  This feature runs Shape and approval on scripted packages in a small temporary project. Its one
  check script records what it sees, and fails with exit 2, printing the path it objects to, when
  the replaced helper is missing or when a driver file holds the word Alpha three times.

  Background:
    Given static-base-run-keeps-replaced-files: an earlier Intent owns the executable tracked file "features/steps/old__driver/observe.cjs"

  Scenario: A failure of an added file is refused although the package replaces an earlier file
    When static-base-run-keeps-replaced-files: Shape runs on a package that replaces it with valid content and adds "features/steps/new__driver/collect.exs" with "Alpha" three times
    Then static-base-run-keeps-replaced-files: the static checks refuse the submission naming only "features/steps/new__driver/collect.exs"
    And static-base-run-keeps-replaced-files: the check is recorded as "attributable"
    And static-base-run-keeps-replaced-files: nothing is published and the checkout file keeps its original bytes
    And static-base-run-keeps-replaced-files: the base run saw the replaced file with its original bytes and as "executable"
    And static-base-run-keeps-replaced-files: the base run saw the added file as "absent"

  Scenario: The next check sees the files of the package again after a base run
    When static-base-run-keeps-replaced-files: Shape runs on the same package with a second configured check
    Then static-base-run-keeps-replaced-files: after the first base run the second check saw the replaced file as "replacement" and the added file as "present"

  Scenario: A failure that only the replacement causes is refused naming the replaced file
    When static-base-run-keeps-replaced-files: Shape runs on a package whose replacement holds "Alpha" three times and whose added file is valid
    Then static-base-run-keeps-replaced-files: the static checks refuse the submission naming only "features/steps/old__driver/observe.cjs"
    And static-base-run-keeps-replaced-files: the check is recorded as "attributable"

  Scenario: A base result stored under the old rule is not reused for a package with a replaced file
    When static-base-run-keeps-replaced-files: Shape runs on the first package with a failing base result stored for the tree without the replaced file
    Then static-base-run-keeps-replaced-files: the static checks refuse the submission naming only "features/steps/new__driver/collect.exs"
    And static-base-run-keeps-replaced-files: the base run saw the replaced file with its original bytes and as "executable"
    And static-base-run-keeps-replaced-files: a stored base result for a package without replaced files is still reused

  Scenario: The base run after a timed-out check sees the original file
    When static-base-run-keeps-replaced-files: Shape runs on the first package with every failing run of the check timing out
    Then static-base-run-keeps-replaced-files: the submission is refused with "Static check check timed out after 1800 s, alone and beside other checks"
    And static-base-run-keeps-replaced-files: the base run saw the replaced file with its original bytes and as "executable"

  Scenario: Approval without a recorded static result refuses the same package
    When static-base-run-keeps-replaced-files: approval runs on the first package without a recorded static result
    Then static-base-run-keeps-replaced-files: the static checks refuse the submission naming only "features/steps/new__driver/collect.exs"
    And static-base-run-keeps-replaced-files: nothing is published and the checkout file keeps its original bytes
    And static-base-run-keeps-replaced-files: the base run saw the replaced file with its original bytes and as "executable"
