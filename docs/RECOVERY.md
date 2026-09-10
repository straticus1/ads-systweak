# Recovery and activity

Open **Recovery & Activity** in `ads-systweak gui` or the local web interface.
The native entry point requires a macOS cgo build. Use one running app instance
when restoring or importing a configuration.

## Inspect and export receipts

Load receipts to see the affected preference or command tweak, receipt date,
original type, user/current-host scope, risk and restore availability. Original
values are omitted from the list. Invalid, unsupported or missing command restore
paths remain visible with an explanation; no replacement command is inferred.

Select receipts and choose **Inspect selected originals** to reveal their saved
values, or **Export selected receipts** to download those selected originals.
Exports can contain personal values; they are separate from secret-safe config
exports. Native file exports are written with private permissions. Browser download
permissions are controlled by the browser and operating system. Receipt export is
for inspection/archival; this pass does not import rollback receipts.

## Preview and restore

Select individual receipts or **Select all restorable**, then preview. Each item
states whether restoration writes a saved typed value, deletes a formerly absent
key, or invokes the catalog's typed command restore path. Inspect the selected
originals if you need to see the actual values before confirming. High-risk and
uncataloged preference receipts require a Danger Zone unlock in visual interfaces.

Confirming revalidates the selection and receipt revisions. Changed receipts
invalidate the plan. Progress reports completed attempts; **Stop after current
restore** finishes the in-flight operation before stopping the remaining work.
Successful restores consume their receipts; failed or unattempted restores retain
them. If an operation completed but receipt cleanup or logging failed, inspect the
reported state before retrying. Restoring individual components of a grouped tweak
can leave the group partially restored; select all related receipts to restore it.

Restoration does not edit the staged configuration. A later Apply can therefore
reapply a staged tweak you just restored. Preference restore does not automatically
restart apps; follow activation notes and reopen affected apps or sign out/in.
The previous unpreviewed Defaults Editor restore endpoint now refuses execution
and points to Recovery.

## Portable staged configuration

```json
{
  "version": 1,
  "desired_state": {
    "show-extensions": true,
    "path-bar": false
  }
}
```

Config exports contain known catalog IDs and desired booleans only. They exclude
preapprovals, backup values and unrelated configuration. Import rejects unknown
IDs, duplicate JSON keys, non-boolean values, unknown fields and files over 64 KiB.

Choose **merge** to preserve existing selections, or **replace** to remove staged
IDs absent from the file. Preview shows additions, changes and removals with risk
and compatibility labels. Confirmation saves only the desired state; it never
applies tweaks or imports approvals. Existing local preapprovals are preserved.
If the current config changes after preview, generate a fresh diff. The native
interface reloads after import so controls match the saved plan and Danger Zone
returns to its locked state.

## Activity log

The application records catalog apply/revert operations, native staged-plan
outcomes, restores, config saves/imports, and shared-runner command outcomes.
Entries contain UTC time, a fixed operation/outcome and a SHA-256 reference. They
never contain preference values, command arguments, output, paths or free-form
error messages. Unattempted work is not logged as successful. Restore cancellations
and CLI import/restore cancellations are recorded. UI-only selection edits are not
activity events.

The private `~/.ads-systweak-activity.jsonl` log rotates after approximately 1 MiB,
retaining one `.previous` file. The view returns the latest 500 current-file events.
This is a local troubleshooting record, not a tamper-evident security journal.
Intent logging failures block the covered mutation. If outcome logging fails after
an operation, the error explicitly says the operation may have completed. Command
outcome logging failures print a fixed warning without exposing command details.

## CLI

```sh
ads-systweak recovery list
ads-systweak recovery preview RECEIPT_ID
ads-systweak recovery restore RECEIPT_ID
ads-systweak recovery export RECEIPT_ID
ads-systweak recovery activity
ads-systweak config export
ads-systweak config import staged-config.json --mode merge --preview
ads-systweak config import staged-config.json --mode merge
```

Restore and import print a preview and require `confirm`, unless `--yes` is supplied.
High-risk CLI restores additionally require `--allow-high-risk`. `--dry-run` records
simulation and makes no preference, receipt-consumption or config changes. Activity
metadata may still be written during dry runs. Config transfer preserves compatibility
checks at normal execution time, even when unsupported settings are staged.

## Verification and limits

Tests use temporary receipts, fake preference clients and temporary configurations;
no test restores the user's actual preferences. Coverage includes redaction, explicit
exports, invalid types, symlinks, stale previews, duplicate imports, high-risk guards,
dry runs, stream completion and stop-after-current behavior. New string captures
preserve leading/trailing whitespace. Older receipts may already have lost whitespace
and cannot reconstruct it.

The recovery API serializes mutations within one server. Revision checks detect
changed inputs, but separate app processes are not coordinated by a cross-process
transaction lock. Real command restore certification in macOS VMs and visual/
VoiceOver acceptance remain release work.
