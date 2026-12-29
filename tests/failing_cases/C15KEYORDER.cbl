       IDENTIFICATION DIVISION.
       PROGRAM-ID. C15KEYORDER.
       ENVIRONMENT DIVISION.
       INPUT-OUTPUT SECTION.
       FILE-CONTROL.
           SELECT F ASSIGN TO 'c15.idx' ORGANIZATION INDEXED
               ACCESS DYNAMIC RECORD KEY IS FR FILE STATUS IS S.
       DATA DIVISION.
       FILE SECTION.
       FD F.
       01 FR PIC X.
       WORKING-STORAGE SECTION.
       01 S PIC XX.
       01 E PIC X VALUE 'N'.
       PROCEDURE DIVISION.
       MAIN-P.
           OPEN OUTPUT F.
           MOVE '2' TO FR
           WRITE FR
           MOVE '1' TO FR
           WRITE FR
           CLOSE F.
           OPEN INPUT F.
           PERFORM UNTIL E = 'Y'
             READ F AT END MOVE 'Y' TO E
               NOT AT END DISPLAY FR
             END-READ
           END-PERFORM.
           CLOSE F.
           STOP RUN.
