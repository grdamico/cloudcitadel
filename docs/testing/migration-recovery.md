# Disposable dirty migration recovery

The M2.8 tagged suite exercises the real migration runner against disposable PostgreSQL 18.7. It first installs the approved version 1 migration and records the clean version and table shape. In a separate temporary directory, the test copies the original SQL and adds a failing version 2 fixture. The approved SQL in the repository is left intact.

The fixture issues a table creation and deliberate division by zero within one PostgreSQL query transaction. The runner exits 1 and reports dirty version 2. A separate connection verifies that the fixture table was rolled back and that metadata remains dirty. A normal runner invocation against the original migration directory exits 1 and reports that version 2 is dirty. No automatic force or repair occurs.

The test confirms that version 1 is the last successfully applied version and that the failed migration left no fixture table. It then invokes `Force(1)` through the Go migration library exclusively inside the disposable test. This changes metadata after inspection. It does not repair schema objects. The test verifies clean version 1, the original table shape, a representative insert, and a successful no-change run. Temporary migrations and the database are removed.

For any other database, first stop concurrent migrations, obtain approval, take a backup, inspect the applied schema and transactional effects, and reconcile actual objects before considering a metadata change. The demonstrated recovery applies to this rolled-back fixture. The runtime command provides no force-on-startup option.

The initial failing fixture used explicit BEGIN and COMMIT. After the simulated error, the migration connection was still in an aborted transaction and emitted the generic migration failure. The final fixture uses PostgreSQL's implicit transaction for the query to exercise dirty-state reporting and separately verify rollback from another connection.

Reproduce with the tagged suite in [the coverage procedure](coverage-report.md#collection-and-reconciliation). [Milestone report](../milestones/M2.8.md)
