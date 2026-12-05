#!/bin/bash
source "$(dirname "$0")/_lib.sh"
printf 'module hooklab\n\ngo 1.22\n' > go.mod
printf 'package hooklab\n\nfunc Double(x int) int { return x * 2 }\n' > d.go
printf 'package hooklab\n\nimport "testing"\n\nfunc TestDouble(t *testing.T) {\n\tif Double(2) != 4 {\n\t\tt.Fatal("broken")\n\t}\n}\n' > d_test.go
c "Double"
task "Make git refuse commits that break the tests.
1. cd $DIR && create .git/hooks/pre-commit containing:
     #!/bin/sh
     go vet ./... && go test ./... || { echo 'tests failed: commit blocked'; exit 1; }
   then chmod +x .git/hooks/pre-commit
2. Break Double (return x * 3), git commit -am 'oops'   → blocked.
3. Fix it and commit again → allowed.
For this repo: the same hook in your neetcode-250 clone keeps main green."
