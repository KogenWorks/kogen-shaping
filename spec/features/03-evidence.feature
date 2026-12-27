Feature: Staged evidence manifest

  @EVD-1
  Scenario: Listed files are named without their bodies
    Given a signed-in project with a two-file staged evidence bundle
    And the shaper submits the package
    When the request is shaped with the bundle
    Then shaping exits 0
    And the first model request names both listed files as non-authoritative
    And no model request holds any listed body
    And no model request names or holds the unlisted file
    And the evidence attachment event carries no file body
    And the first model request names the row and the manifest digest

  @EVD-2
  Scenario: A listed file is readable and an unlisted one is not
    Given a signed-in project with a staged evidence bundle
    And symlinks outside the bundle point to the unlisted and listed bundle files
    And the shaper exercises every read, list and search route on the bundle before submitting
    When the request is shaped with the bundle
    Then shaping exits 0
    And the listed file reads returned exactly the listed lines
    And every unlisted bundle read, manifest read, nested read, traversal, symlink escape, list and search was refused as "evidence_unlisted"
    And ancestor list and search hid the bundle entries
    And the model never received the unlisted body
    Given a signed-in project with a staged evidence bundle
    And the shaper reads unlisted bundle files by other spellings before submitting
    When the request is shaped with the bundle
    Then shaping exits 0
    And each of those reads was refused as "evidence_unlisted"
    And the model never received the unlisted body

  @EVD-3
  Scenario: A file changed after verification is never served
    Given a signed-in project with a five-file staged evidence bundle
    And the five listed files are modified, renamed, symlinked, removed and parent-symlinked before the shaper reads them
    When the request is shaped with the bundle
    Then shaping exits 0
    And the modified file read failed with "evidence_file_digest" without serving changed bytes
    And the renamed file read failed with "evidence_file_identity" without serving the file
    And the symlinked file read failed with "evidence_link" without serving the file
    And the removed file read failed with "evidence_missing_file" without serving the file
    And the parent-symlinked file read failed with "evidence_link" without serving the file
    Given a signed-in project with a five-file staged evidence bundle
    And the five listed files are modified, renamed, symlinked, removed and parent-symlinked before the shaper reads them again
    When the request is shaped with the bundle
    Then shaping exits 0
    And each listed file was served once and then refused
    Given a signed-in project with a staged evidence bundle
    And the shaper reads a listed file before and after it changes
    When the request is shaped with the bundle
    Then shaping exits 0
    And only the read before the change returned the file
    Given a signed-in project with a staged evidence bundle
    And the bundle folder is moved behind a symbolic link before the shaper reads a listed file again
    When the request is shaped with the bundle
    Then only the read before the move returned the file
    Given a signed-in project with a staged evidence bundle
    And the local folder is moved behind a symbolic link before the shaper reads a listed file again
    When the request is shaped with the bundle
    Then only the read before the move returned the file

  @EVD-4
  Scenario: A manifest that does not match its digest is refused
    Given a signed-in project with a staged evidence bundle
    When the request is shaped with a wrong digest
    Then the bundle is refused with exit 1 as "evidence_digest_mismatch"
    When the request is shaped with a malformed expected digest
    Then the bundle is refused with exit 2 as "evidence_usage"
    When the manifest file is removed and the request is shaped with the bundle
    Then the bundle is refused with exit 1 as "evidence_missing_manifest"
    When the manifest path is a directory and the request is shaped with the bundle
    Then the bundle is refused with exit 1 as "evidence_missing_manifest"
    Given a signed-in project with an oversized staged evidence manifest
    When the request is shaped with the bundle
    Then the bundle is refused with exit 1 as "evidence_oversized_manifest"
    Given a signed-in project with a staged evidence bundle
    And the shaper asks "Should odd numbers raise?" before it submits
    When the request is shaped with the bundle
    Then shaping exits 5
    When the answer "1: a" is shaped without the bundle
    Then the bundle is refused with exit 1 as "evidence_attachment_changed"
    When the answer "1: a" is shaped with a different staged bundle
    Then the bundle is refused with exit 1 as "evidence_attachment_changed"
    Given a signed-in project with a staged evidence bundle
    And the shaper reads once, asks in two rounds and then submits unread
    When the request is shaped with the bundle
    Then shaping exits 5
    And the answer "1: a" with another manifest or path is refused as "evidence_attachment_changed"
    When the answer "1: a" is shaped
    Then shaping exits 5
    And the answer "1: b" with another manifest or path is refused as "evidence_attachment_changed"
    When the answer "1: b" is shaped
    Then shaping exits 0
    Given a signed-in project
    And the shaper asks "Should odd numbers raise?" before it submits
    When the request is shaped
    Then shaping exits 5
    When a staged bundle is added and the answer "1: a" is shaped with it
    Then the bundle is refused with exit 1 as "evidence_attachment_changed"
    And every manifest digest but the exact one is refused as "evidence_digest_mismatch"

  @EVD-5
  Scenario: A manifest outside the local folder is refused
    Given a signed-in project with a staged evidence bundle
    When the request is shaped with the manifest outside the local folder
    Then the bundle is refused with exit 1 as "evidence_outside_local"
    When the request is shaped with a manifest directly under .kogen
    Then the bundle is refused with exit 1 as "evidence_outside_local"
    When the request is shaped with a manifest under a sibling local prefix
    Then the bundle is refused with exit 1 as "evidence_outside_local"
    When the request is shaped with a manifest whose interior path contains .kogen/local
    Then the bundle is refused with exit 1 as "evidence_outside_local"
    When the request is shaped with a traversal manifest path
    Then the bundle is refused with exit 1 as "evidence_outside_local"
    When the request is shaped with an absolute manifest path outside the checkout
    Then the bundle is refused with exit 1 as "evidence_outside_local"
    And every manifest with an unsafe listed path is refused as "evidence_unsafe_key"
    Given a signed-in project with a staged evidence bundle
    And the shaper submits the package
    When the request is shaped with the absolute manifest path inside local
    Then shaping exits 0
    Given a signed-in project with a staged evidence bundle
    When the request is shaped with the local folder itself as the manifest
    Then the bundle is refused with exit 1 as "evidence_outside_local"

  @EVD-6
  Scenario: A linked file is refused
    Then every bundle reached through a symbolic link is refused as "evidence_link"

  @EVD-7
  Scenario: A manifest with an unknown field is refused
    Given a signed-in project with a staged evidence bundle
    And the manifest lists more than 256 files
    When the request is shaped with the bundle
    Then the bundle is refused with exit 1 as "evidence_too_many_entries"
    And every manifest with a field other than row and files is refused as "evidence_malformed_manifest"
    Given a signed-in project with a bundle at every size limit
    And the shaper submits the package
    When the request is shaped with the bundle
    Then shaping exits 0
    And every manifest of another form is refused as "evidence_malformed_manifest"
    And every manifest with a malformed listed digest is refused as "evidence_malformed_entry"

  @EVD-8
  Scenario: A listed file that differs from the manifest is refused
    Then every bundle with a changed listed file is refused as "evidence_file_digest"
    And every bundle with a listed folder or an oversized listed file is refused

  @EVD-9
  Scenario: A listed file that is missing is refused
    Then every bundle with a missing listed file is refused as "evidence_missing_file"
