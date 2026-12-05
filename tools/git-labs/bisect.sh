#!/bin/bash
source "$(dirname "$0")/_lib.sh"
cat > go.mod <<'GO'
module bisectlab

go 1.22
GO
cat > sum.go <<'GO'
package bisectlab

// Sum adds the numbers.
func Sum(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}
GO
cat > sum_test.go <<'GO'
package bisectlab

import "testing"

func TestSum(t *testing.T) {
	if got := Sum([]int{1, 2, 3, 4}); got != 10 {
		t.Fatalf("Sum = %d, want 10", got)
	}
}
GO
c "Sum with tests"
BAD=$(( (RANDOM % 30) + 5 ))
for i in $(seq 1 40); do
  echo "// change $i" >> notes.go.txt
  if [ "$i" -eq "$BAD" ]; then
    sed -i.bak 's/for _, n := range nums {/for _, n := range nums[1:] {/' sum.go && rm -f sum.go.bak
  fi
  c "Refactor step $i"
done
task "TestSum passes at the first commit and fails now. 40 commits in between. Find the culprit fast.
1. cd $DIR && go test ./...   (fails)
2. git bisect start && git bisect bad && git bisect good \$(git rev-list --max-parents=0 HEAD)
3. Let git drive: git bisect run go test ./...
4. It prints 'X is the first bad commit'. git show it. Then git bisect reset.
About 6 steps instead of 40: that's binary search, the same idea as LeetCode 704."
