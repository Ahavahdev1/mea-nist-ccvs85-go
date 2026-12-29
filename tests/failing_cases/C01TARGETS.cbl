       IDENTIFICATION DIVISION.
       PROGRAM-ID. C01TARGETS.
       DATA DIVISION.
       WORKING-STORAGE SECTION.
       01 A PIC 9(3) VALUE 0.
       01 B PIC 9(3) VALUE 0.
       PROCEDURE DIVISION.
       MAIN-P.
           ADD 5 TO A
                    B.
           MOVE 7 TO A
                     B.
           DISPLAY A ' ' B.
           STOP RUN.
