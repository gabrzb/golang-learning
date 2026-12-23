# Solutions: logging and time

The code exercises are solved in [exercises.go](exercises.go).

## Predict first

**A.** Compiles and prints `2026-03-03`. One month after January 31 would be February 31, which doesn't exist. `AddDate` carries the extra days over to March.

**B.** Compiles and prints `false true`. They are the same instant in two time zones. `==` also compares the zone, so use `Equal`.
