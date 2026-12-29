# Failing cases

Seventeen small COBOL programs, each reduced from a difference between the Go port of the AWS
CardDemo programs ([`modernized-go`, commit 99e994d](https://github.com/Ahavahdev1/aws-mainframe-modernization-carddemo/tree/99e994d81606cd0da2a83a7de31fbc2a29ae04e9/modernized-go))
and the original COBOL. `expected/NAME.txt` is the output of the original program and its exit code,
from GnuCOBOL 3.2 (`cobc -x -std=ibm -fsign=EBCDIC`).

The cases were derived from the generated CardDemo code. They have not been run through the MEA
engine, so a case may already pass.

## Run

```sh
sh run.sh                        # the COBOL originals, needs GnuCOBOL 3.2
sh run.sh --bin DIR              # your programs: DIR/C01TARGETS, DIR/C02CONTINUE, ...
sh run.sh --bin DIR C05THRU      # one case
```

Every case runs in an empty directory of its own. The runner compares standard output and the exit code,
and ends with 1 when a case fails.

## Cases

| Case | What it checks |
|---|---|
| `C01TARGETS` | `ADD` and `MOVE` with a second target on the next line; a line with only `B.` is an operand, not a paragraph |
| `C02CONTINUE` | `WHEN '00' CONTINUE` is a branch of its own, not joined with the next `WHEN` |
| `C03SENTENCE` | `ELSE NEXT SENTENCE` leaves the whole sentence, here the `PERFORM` loop |
| `C04READINTO` | `READ f INTO x` fills the working-storage copy too |
| `C05THRU` | `PERFORM a THRU b UNTIL c` is a loop |
| `C06GROUPMOVE` | `MOVE` of a record to a group fills the fields of the group |
| `C07SETTRUE` | `SET condition TO TRUE` stores the value of the 88-level |
| `C08REDEFINES` | a store through a `REDEFINES` is seen through the other name |
| `C09BINARY` | `COMP` and `COMP-3` fields have their binary and packed bytes in a record |
| `C10OVERFLOW` | overflow: without `ON SIZE ERROR` the high-order digits are cut off (999 + 2 gives 001), with it the target is unchanged |
| `C11COND88` | 88-levels with a hexadecimal value on a group select the right `WHEN` |
| `C12CALL` | a `CALL` of a program that does not exist ends the run with an error; `AFTER` is not printed (IBM: abend S806) |
| `C13NOFILE` | `OPEN INPUT` of a missing file gives file status 35 |
| `C14DISPLAY` | `DISPLAY` keeps leading zeros, prints no decimal point for `V`, and prints edited fields and groups as they are stored |
| `C15KEYORDER` | an indexed file is read in key order, not in the order of the writes |
| `C16NOCLOSE` | a written record is in the file when the program ends without `CLOSE` |
| `C17SSA` | a structured SSA keeps its qualification, with a packed key value, in 26 bytes |

The files of this folder are contributed under the repository's Apache-2.0 license.
