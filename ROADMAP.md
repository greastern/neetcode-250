# Roadmap: the NeetCode 250 as a ladder

249 problems in 18 patterns. ⭐ = also in the NeetCode 150 (do these first if time is short). 🔒 = LeetCode Premium (free to practice on neetcode.io).

**Levels:** L0 kata (language mechanics, in this repo) → L1 Easy → L2 Medium (first half) → L3 Medium (second half) → L4 Hard. Inside a level, go top to bottom: NeetCode ordered them so each one builds on the one before.

Don't work through this file by hand. Run `go run ./coach today` and it picks from this list based on how you're doing. This file is the map.

Unlock order (NeetCode roadmap): a pattern opens once its prerequisites reach a rating of 1075.

## Arrays & Hashing

Prerequisites: none, start here

| Level | # | Problem | Difficulty |
|---|---|---|---|
| L0 | kata | `go/katas/arrays_hashing` + `swift/Sources/Katas` (maps/dictionaries, counting, de-duplicating) | Kata |
| L1 | 1929 | [Concatenation of Array](https://leetcode.com/problems/concatenation-of-array/) | Easy |
| L1 | 217 | [Contains Duplicate](https://leetcode.com/problems/contains-duplicate/) ⭐ | Easy |
| L1 | 242 | [Valid Anagram](https://leetcode.com/problems/valid-anagram/) ⭐ | Easy |
| L1 | 1 | [Two Sum](https://leetcode.com/problems/two-sum/) ⭐ | Easy |
| L1 | 14 | [Longest Common Prefix](https://leetcode.com/problems/longest-common-prefix/) | Easy |
| L1 | 27 | [Remove Element](https://leetcode.com/problems/remove-element/) | Easy |
| L1 | 169 | [Majority Element](https://leetcode.com/problems/majority-element/) | Easy |
| L1 | 705 | [Design HashSet](https://leetcode.com/problems/design-hashset/) | Easy |
| L1 | 706 | [Design HashMap](https://leetcode.com/problems/design-hashmap/) | Easy |
| L2 | 49 | [Group Anagrams](https://leetcode.com/problems/group-anagrams/) ⭐ | Medium |
| L2 | 912 | [Sort an Array](https://leetcode.com/problems/sort-an-array/) | Medium |
| L2 | 75 | [Sort Colors](https://leetcode.com/problems/sort-colors/) | Medium |
| L2 | 347 | [Top K Frequent Elements](https://leetcode.com/problems/top-k-frequent-elements/) ⭐ | Medium |
| L2 | 271 | [Encode and Decode Strings](https://leetcode.com/problems/encode-and-decode-strings/) ⭐ 🔒 | Medium |
| L2 | 304 | [Range Sum Query 2D - Immutable](https://leetcode.com/problems/range-sum-query-2d-immutable/) | Medium |
| L3 | 238 | [Product of Array Except Self](https://leetcode.com/problems/product-of-array-except-self/) ⭐ | Medium |
| L3 | 36 | [Valid Sudoku](https://leetcode.com/problems/valid-sudoku/) ⭐ | Medium |
| L3 | 128 | [Longest Consecutive Sequence](https://leetcode.com/problems/longest-consecutive-sequence/) ⭐ | Medium |
| L3 | 122 | [Best Time to Buy and Sell Stock II](https://leetcode.com/problems/best-time-to-buy-and-sell-stock-ii/) | Medium |
| L3 | 229 | [Majority Element II](https://leetcode.com/problems/majority-element-ii/) | Medium |
| L3 | 560 | [Subarray Sum Equals K](https://leetcode.com/problems/subarray-sum-equals-k/) | Medium |
| L4 | 41 | [First Missing Positive](https://leetcode.com/problems/first-missing-positive/) | Hard |

## Two Pointers

Prerequisites: Arrays & Hashing

| Level | # | Problem | Difficulty |
|---|---|---|---|
| L0 | kata | `go/katas/two_pointers` + `swift/Sources/Katas` (index arithmetic, swapping in place, strings as bytes/characters) | Kata |
| L1 | 344 | [Reverse String](https://leetcode.com/problems/reverse-string/) | Easy |
| L1 | 125 | [Valid Palindrome](https://leetcode.com/problems/valid-palindrome/) ⭐ | Easy |
| L1 | 680 | [Valid Palindrome II](https://leetcode.com/problems/valid-palindrome-ii/) | Easy |
| L1 | 1768 | [Merge Strings Alternately](https://leetcode.com/problems/merge-strings-alternately/) | Easy |
| L1 | 88 | [Merge Sorted Array](https://leetcode.com/problems/merge-sorted-array/) | Easy |
| L1 | 26 | [Remove Duplicates from Sorted Array](https://leetcode.com/problems/remove-duplicates-from-sorted-array/) | Easy |
| L2 | 167 | [Two Sum II - Input Array Is Sorted](https://leetcode.com/problems/two-sum-ii-input-array-is-sorted/) ⭐ | Medium |
| L2 | 15 | [3Sum](https://leetcode.com/problems/3sum/) ⭐ | Medium |
| L2 | 18 | [4Sum](https://leetcode.com/problems/4sum/) | Medium |
| L3 | 189 | [Rotate Array](https://leetcode.com/problems/rotate-array/) | Medium |
| L3 | 11 | [Container With Most Water](https://leetcode.com/problems/container-with-most-water/) ⭐ | Medium |
| L3 | 881 | [Boats to Save People](https://leetcode.com/problems/boats-to-save-people/) | Medium |
| L4 | 42 | [Trapping Rain Water](https://leetcode.com/problems/trapping-rain-water/) ⭐ | Hard |

## Stack

Prerequisites: Arrays & Hashing

| Level | # | Problem | Difficulty |
|---|---|---|---|
| L0 | kata | `go/katas/stack` + `swift/Sources/Katas` (a generic Stack type (slices in Go, arrays in Swift)) | Kata |
| L1 | 682 | [Baseball Game](https://leetcode.com/problems/baseball-game/) | Easy |
| L1 | 20 | [Valid Parentheses](https://leetcode.com/problems/valid-parentheses/) ⭐ | Easy |
| L1 | 225 | [Implement Stack using Queues](https://leetcode.com/problems/implement-stack-using-queues/) | Easy |
| L1 | 232 | [Implement Queue using Stacks](https://leetcode.com/problems/implement-queue-using-stacks/) | Easy |
| L2 | 155 | [Min Stack](https://leetcode.com/problems/min-stack/) ⭐ | Medium |
| L2 | 150 | [Evaluate Reverse Polish Notation](https://leetcode.com/problems/evaluate-reverse-polish-notation/) ⭐ | Medium |
| L2 | 735 | [Asteroid Collision](https://leetcode.com/problems/asteroid-collision/) | Medium |
| L2 | 739 | [Daily Temperatures](https://leetcode.com/problems/daily-temperatures/) ⭐ | Medium |
| L3 | 901 | [Online Stock Span](https://leetcode.com/problems/online-stock-span/) | Medium |
| L3 | 853 | [Car Fleet](https://leetcode.com/problems/car-fleet/) ⭐ | Medium |
| L3 | 71 | [Simplify Path](https://leetcode.com/problems/simplify-path/) | Medium |
| L3 | 394 | [Decode String](https://leetcode.com/problems/decode-string/) | Medium |
| L4 | 895 | [Maximum Frequency Stack](https://leetcode.com/problems/maximum-frequency-stack/) | Hard |
| L4 | 84 | [Largest Rectangle in Histogram](https://leetcode.com/problems/largest-rectangle-in-histogram/) ⭐ | Hard |

## Binary Search

Prerequisites: Two Pointers

| Level | # | Problem | Difficulty |
|---|---|---|---|
| L0 | kata | `go/katas/binary_search` + `swift/Sources/Katas` (lower bound without off-by-one errors) | Kata |
| L1 | 704 | [Binary Search](https://leetcode.com/problems/binary-search/) ⭐ | Easy |
| L1 | 35 | [Search Insert Position](https://leetcode.com/problems/search-insert-position/) | Easy |
| L1 | 374 | [Guess Number Higher or Lower](https://leetcode.com/problems/guess-number-higher-or-lower/) | Easy |
| L1 | 69 | [Sqrt(x)](https://leetcode.com/problems/sqrtx/) | Easy |
| L2 | 74 | [Search a 2D Matrix](https://leetcode.com/problems/search-a-2d-matrix/) ⭐ | Medium |
| L2 | 875 | [Koko Eating Bananas](https://leetcode.com/problems/koko-eating-bananas/) ⭐ | Medium |
| L2 | 1011 | [Capacity To Ship Packages Within D Days](https://leetcode.com/problems/capacity-to-ship-packages-within-d-days/) | Medium |
| L2 | 153 | [Find Minimum in Rotated Sorted Array](https://leetcode.com/problems/find-minimum-in-rotated-sorted-array/) ⭐ | Medium |
| L3 | 33 | [Search in Rotated Sorted Array](https://leetcode.com/problems/search-in-rotated-sorted-array/) ⭐ | Medium |
| L3 | 81 | [Search in Rotated Sorted Array II](https://leetcode.com/problems/search-in-rotated-sorted-array-ii/) | Medium |
| L3 | 981 | [Time Based Key-Value Store](https://leetcode.com/problems/time-based-key-value-store/) ⭐ | Medium |
| L4 | 410 | [Split Array Largest Sum](https://leetcode.com/problems/split-array-largest-sum/) | Hard |
| L4 | 4 | [Median of Two Sorted Arrays](https://leetcode.com/problems/median-of-two-sorted-arrays/) ⭐ | Hard |
| L4 | 1095 | [Find in Mountain Array](https://leetcode.com/problems/find-in-mountain-array/) | Hard |

## Sliding Window

Prerequisites: Two Pointers

| Level | # | Problem | Difficulty |
|---|---|---|---|
| L0 | kata | `go/katas/sliding_window` + `swift/Sources/Katas` (fixed-size window sums) | Kata |
| L1 | 219 | [Contains Duplicate II](https://leetcode.com/problems/contains-duplicate-ii/) | Easy |
| L1 | 121 | [Best Time to Buy and Sell Stock](https://leetcode.com/problems/best-time-to-buy-and-sell-stock/) ⭐ | Easy |
| L2 | 3 | [Longest Substring Without Repeating Characters](https://leetcode.com/problems/longest-substring-without-repeating-characters/) ⭐ | Medium |
| L2 | 424 | [Longest Repeating Character Replacement](https://leetcode.com/problems/longest-repeating-character-replacement/) ⭐ | Medium |
| L2 | 567 | [Permutation in String](https://leetcode.com/problems/permutation-in-string/) ⭐ | Medium |
| L3 | 209 | [Minimum Size Subarray Sum](https://leetcode.com/problems/minimum-size-subarray-sum/) | Medium |
| L3 | 658 | [Find K Closest Elements](https://leetcode.com/problems/find-k-closest-elements/) | Medium |
| L4 | 76 | [Minimum Window Substring](https://leetcode.com/problems/minimum-window-substring/) ⭐ | Hard |
| L4 | 239 | [Sliding Window Maximum](https://leetcode.com/problems/sliding-window-maximum/) ⭐ | Hard |

## Linked List

Prerequisites: Two Pointers

| Level | # | Problem | Difficulty |
|---|---|---|---|
| L0 | kata | `go/katas/linked_list` + `swift/Sources/Katas` (pointers/references, building and walking lists) | Kata |
| L1 | 206 | [Reverse Linked List](https://leetcode.com/problems/reverse-linked-list/) ⭐ | Easy |
| L1 | 21 | [Merge Two Sorted Lists](https://leetcode.com/problems/merge-two-sorted-lists/) ⭐ | Easy |
| L1 | 141 | [Linked List Cycle](https://leetcode.com/problems/linked-list-cycle/) ⭐ | Easy |
| L2 | 143 | [Reorder List](https://leetcode.com/problems/reorder-list/) ⭐ | Medium |
| L2 | 19 | [Remove Nth Node From End of List](https://leetcode.com/problems/remove-nth-node-from-end-of-list/) ⭐ | Medium |
| L2 | 138 | [Copy List with Random Pointer](https://leetcode.com/problems/copy-list-with-random-pointer/) ⭐ | Medium |
| L2 | 2 | [Add Two Numbers](https://leetcode.com/problems/add-two-numbers/) ⭐ | Medium |
| L3 | 287 | [Find the Duplicate Number](https://leetcode.com/problems/find-the-duplicate-number/) ⭐ | Medium |
| L3 | 92 | [Reverse Linked List II](https://leetcode.com/problems/reverse-linked-list-ii/) | Medium |
| L3 | 622 | [Design Circular Queue](https://leetcode.com/problems/design-circular-queue/) | Medium |
| L3 | 146 | [LRU Cache](https://leetcode.com/problems/lru-cache/) ⭐ | Medium |
| L4 | 460 | [LFU Cache](https://leetcode.com/problems/lfu-cache/) | Hard |
| L4 | 23 | [Merge k Sorted Lists](https://leetcode.com/problems/merge-k-sorted-lists/) ⭐ | Hard |
| L4 | 25 | [Reverse Nodes in k-Group](https://leetcode.com/problems/reverse-nodes-in-k-group/) ⭐ | Hard |

## Trees

Prerequisites: Binary Search, Linked List

| Level | # | Problem | Difficulty |
|---|---|---|---|
| L0 | kata | `go/katas/trees` + `swift/Sources/Katas` (recursion and BFS with a queue) | Kata |
| L1 | 94 | [Binary Tree Inorder Traversal](https://leetcode.com/problems/binary-tree-inorder-traversal/) | Easy |
| L1 | 144 | [Binary Tree Preorder Traversal](https://leetcode.com/problems/binary-tree-preorder-traversal/) | Easy |
| L1 | 145 | [Binary Tree Postorder Traversal](https://leetcode.com/problems/binary-tree-postorder-traversal/) | Easy |
| L1 | 226 | [Invert Binary Tree](https://leetcode.com/problems/invert-binary-tree/) ⭐ | Easy |
| L1 | 104 | [Maximum Depth of Binary Tree](https://leetcode.com/problems/maximum-depth-of-binary-tree/) ⭐ | Easy |
| L1 | 543 | [Diameter of Binary Tree](https://leetcode.com/problems/diameter-of-binary-tree/) ⭐ | Easy |
| L1 | 110 | [Balanced Binary Tree](https://leetcode.com/problems/balanced-binary-tree/) ⭐ | Easy |
| L1 | 100 | [Same Tree](https://leetcode.com/problems/same-tree/) ⭐ | Easy |
| L1 | 572 | [Subtree of Another Tree](https://leetcode.com/problems/subtree-of-another-tree/) ⭐ | Easy |
| L2 | 235 | [Lowest Common Ancestor of a Binary Search Tree](https://leetcode.com/problems/lowest-common-ancestor-of-a-binary-search-tree/) ⭐ | Medium |
| L2 | 701 | [Insert into a Binary Search Tree](https://leetcode.com/problems/insert-into-a-binary-search-tree/) | Medium |
| L2 | 450 | [Delete Node in a BST](https://leetcode.com/problems/delete-node-in-a-bst/) | Medium |
| L2 | 102 | [Binary Tree Level Order Traversal](https://leetcode.com/problems/binary-tree-level-order-traversal/) ⭐ | Medium |
| L2 | 199 | [Binary Tree Right Side View](https://leetcode.com/problems/binary-tree-right-side-view/) ⭐ | Medium |
| L2 | 427 | [Construct Quad Tree](https://leetcode.com/problems/construct-quad-tree/) | Medium |
| L3 | 1448 | [Count Good Nodes in Binary Tree](https://leetcode.com/problems/count-good-nodes-in-binary-tree/) ⭐ | Medium |
| L3 | 98 | [Validate Binary Search Tree](https://leetcode.com/problems/validate-binary-search-tree/) ⭐ | Medium |
| L3 | 230 | [Kth Smallest Element in a BST](https://leetcode.com/problems/kth-smallest-element-in-a-bst/) ⭐ | Medium |
| L3 | 105 | [Construct Binary Tree from Preorder and Inorder Traversal](https://leetcode.com/problems/construct-binary-tree-from-preorder-and-inorder-traversal/) ⭐ | Medium |
| L3 | 337 | [House Robber III](https://leetcode.com/problems/house-robber-iii/) | Medium |
| L3 | 1325 | [Delete Leaves With a Given Value](https://leetcode.com/problems/delete-leaves-with-a-given-value/) | Medium |
| L4 | 124 | [Binary Tree Maximum Path Sum](https://leetcode.com/problems/binary-tree-maximum-path-sum/) ⭐ | Hard |
| L4 | 297 | [Serialize and Deserialize Binary Tree](https://leetcode.com/problems/serialize-and-deserialize-binary-tree/) ⭐ | Hard |

## Tries

Prerequisites: Trees

| Level | # | Problem | Difficulty |
|---|---|---|---|
| L0 | kata | `go/katas/tries` + `swift/Sources/Katas` (nested maps of children, prefix walk) | Kata |
| L2 | 208 | [Implement Trie (Prefix Tree)](https://leetcode.com/problems/implement-trie-prefix-tree/) ⭐ | Medium |
| L2 | 211 | [Design Add and Search Words Data Structure](https://leetcode.com/problems/design-add-and-search-words-data-structure/) ⭐ | Medium |
| L3 | 2707 | [Extra Characters in a String](https://leetcode.com/problems/extra-characters-in-a-string/) | Medium |
| L4 | 212 | [Word Search II](https://leetcode.com/problems/word-search-ii/) ⭐ | Hard |

## Heap / Priority Queue

Prerequisites: Trees

| Level | # | Problem | Difficulty |
|---|---|---|---|
| L0 | kata | `go/katas/heap` + `swift/Sources/Katas` (container/heap in Go; hand-written MinHeap in Swift (Swift has no built-in heap)) | Kata |
| L1 | 703 | [Kth Largest Element in a Stream](https://leetcode.com/problems/kth-largest-element-in-a-stream/) ⭐ | Easy |
| L1 | 1046 | [Last Stone Weight](https://leetcode.com/problems/last-stone-weight/) ⭐ | Easy |
| L2 | 973 | [K Closest Points to Origin](https://leetcode.com/problems/k-closest-points-to-origin/) ⭐ | Medium |
| L2 | 215 | [Kth Largest Element in an Array](https://leetcode.com/problems/kth-largest-element-in-an-array/) ⭐ | Medium |
| L2 | 621 | [Task Scheduler](https://leetcode.com/problems/task-scheduler/) ⭐ | Medium |
| L2 | 355 | [Design Twitter](https://leetcode.com/problems/design-twitter/) ⭐ | Medium |
| L3 | 1834 | [Single-Threaded CPU](https://leetcode.com/problems/single-threaded-cpu/) | Medium |
| L3 | 767 | [Reorganize String](https://leetcode.com/problems/reorganize-string/) | Medium |
| L3 | 1405 | [Longest Happy String](https://leetcode.com/problems/longest-happy-string/) | Medium |
| L3 | 1094 | [Car Pooling](https://leetcode.com/problems/car-pooling/) | Medium |
| L4 | 295 | [Find Median from Data Stream](https://leetcode.com/problems/find-median-from-data-stream/) ⭐ | Hard |
| L4 | 502 | [IPO](https://leetcode.com/problems/ipo/) | Hard |

## Backtracking

Prerequisites: Trees

| Level | # | Problem | Difficulty |
|---|---|---|---|
| L0 | kata | `go/katas/backtracking` + `swift/Sources/Katas` (choose / explore / un-choose) | Kata |
| L1 | 1863 | [Sum of All Subset XOR Totals](https://leetcode.com/problems/sum-of-all-subset-xor-totals/) | Easy |
| L2 | 78 | [Subsets](https://leetcode.com/problems/subsets/) ⭐ | Medium |
| L2 | 39 | [Combination Sum](https://leetcode.com/problems/combination-sum/) ⭐ | Medium |
| L2 | 40 | [Combination Sum II](https://leetcode.com/problems/combination-sum-ii/) ⭐ | Medium |
| L2 | 77 | [Combinations](https://leetcode.com/problems/combinations/) | Medium |
| L2 | 46 | [Permutations](https://leetcode.com/problems/permutations/) ⭐ | Medium |
| L2 | 90 | [Subsets II](https://leetcode.com/problems/subsets-ii/) ⭐ | Medium |
| L2 | 47 | [Permutations II](https://leetcode.com/problems/permutations-ii/) | Medium |
| L3 | 22 | [Generate Parentheses](https://leetcode.com/problems/generate-parentheses/) ⭐ | Medium |
| L3 | 79 | [Word Search](https://leetcode.com/problems/word-search/) ⭐ | Medium |
| L3 | 131 | [Palindrome Partitioning](https://leetcode.com/problems/palindrome-partitioning/) ⭐ | Medium |
| L3 | 17 | [Letter Combinations of a Phone Number](https://leetcode.com/problems/letter-combinations-of-a-phone-number/) ⭐ | Medium |
| L3 | 473 | [Matchsticks to Square](https://leetcode.com/problems/matchsticks-to-square/) | Medium |
| L3 | 698 | [Partition to K Equal Sum Subsets](https://leetcode.com/problems/partition-to-k-equal-sum-subsets/) | Medium |
| L4 | 51 | [N-Queens](https://leetcode.com/problems/n-queens/) ⭐ | Hard |
| L4 | 52 | [N-Queens II](https://leetcode.com/problems/n-queens-ii/) | Hard |
| L4 | 140 | [Word Break II](https://leetcode.com/problems/word-break-ii/) | Hard |

## Graphs

Prerequisites: Backtracking

| Level | # | Problem | Difficulty |
|---|---|---|---|
| L0 | kata | `go/katas/graphs` + `swift/Sources/Katas` (adjacency lists, BFS flood fill on a grid) | Kata |
| L1 | 463 | [Island Perimeter](https://leetcode.com/problems/island-perimeter/) | Easy |
| L1 | 953 | [Verifying an Alien Dictionary](https://leetcode.com/problems/verifying-an-alien-dictionary/) | Easy |
| L1 | 997 | [Find the Town Judge](https://leetcode.com/problems/find-the-town-judge/) | Easy |
| L2 | 200 | [Number of Islands](https://leetcode.com/problems/number-of-islands/) ⭐ | Medium |
| L2 | 695 | [Max Area of Island](https://leetcode.com/problems/max-area-of-island/) ⭐ | Medium |
| L2 | 133 | [Clone Graph](https://leetcode.com/problems/clone-graph/) ⭐ | Medium |
| L2 | 286 | [Walls and Gates](https://leetcode.com/problems/walls-and-gates/) ⭐ 🔒 | Medium |
| L2 | 994 | [Rotting Oranges](https://leetcode.com/problems/rotting-oranges/) ⭐ | Medium |
| L2 | 417 | [Pacific Atlantic Water Flow](https://leetcode.com/problems/pacific-atlantic-water-flow/) ⭐ | Medium |
| L2 | 130 | [Surrounded Regions](https://leetcode.com/problems/surrounded-regions/) ⭐ | Medium |
| L2 | 752 | [Open the Lock](https://leetcode.com/problems/open-the-lock/) | Medium |
| L2 | 207 | [Course Schedule](https://leetcode.com/problems/course-schedule/) ⭐ | Medium |
| L3 | 210 | [Course Schedule II](https://leetcode.com/problems/course-schedule-ii/) ⭐ | Medium |
| L3 | 261 | [Graph Valid Tree](https://leetcode.com/problems/graph-valid-tree/) ⭐ 🔒 | Medium |
| L3 | 1462 | [Course Schedule IV](https://leetcode.com/problems/course-schedule-iv/) | Medium |
| L3 | 323 | [Number of Connected Components in an Undirected Graph](https://leetcode.com/problems/number-of-connected-components-in-an-undirected-graph/) ⭐ 🔒 | Medium |
| L3 | 684 | [Redundant Connection](https://leetcode.com/problems/redundant-connection/) ⭐ | Medium |
| L3 | 721 | [Accounts Merge](https://leetcode.com/problems/accounts-merge/) | Medium |
| L3 | 399 | [Evaluate Division](https://leetcode.com/problems/evaluate-division/) | Medium |
| L3 | 310 | [Minimum Height Trees](https://leetcode.com/problems/minimum-height-trees/) | Medium |
| L4 | 127 | [Word Ladder](https://leetcode.com/problems/word-ladder/) ⭐ | Hard |

## 1-D Dynamic Programming

Prerequisites: Backtracking

| Level | # | Problem | Difficulty |
|---|---|---|---|
| L0 | kata | `go/katas/dp_1d` + `swift/Sources/Katas` (memoization vs tabulation) | Kata |
| L1 | 70 | [Climbing Stairs](https://leetcode.com/problems/climbing-stairs/) ⭐ | Easy |
| L1 | 746 | [Min Cost Climbing Stairs](https://leetcode.com/problems/min-cost-climbing-stairs/) ⭐ | Easy |
| L1 | 1137 | [N-th Tribonacci Number](https://leetcode.com/problems/n-th-tribonacci-number/) | Easy |
| L2 | 198 | [House Robber](https://leetcode.com/problems/house-robber/) ⭐ | Medium |
| L2 | 213 | [House Robber II](https://leetcode.com/problems/house-robber-ii/) ⭐ | Medium |
| L2 | 5 | [Longest Palindromic Substring](https://leetcode.com/problems/longest-palindromic-substring/) ⭐ | Medium |
| L2 | 647 | [Palindromic Substrings](https://leetcode.com/problems/palindromic-substrings/) ⭐ | Medium |
| L2 | 91 | [Decode Ways](https://leetcode.com/problems/decode-ways/) ⭐ | Medium |
| L2 | 322 | [Coin Change](https://leetcode.com/problems/coin-change/) ⭐ | Medium |
| L2 | 152 | [Maximum Product Subarray](https://leetcode.com/problems/maximum-product-subarray/) ⭐ | Medium |
| L3 | 139 | [Word Break](https://leetcode.com/problems/word-break/) ⭐ | Medium |
| L3 | 300 | [Longest Increasing Subsequence](https://leetcode.com/problems/longest-increasing-subsequence/) ⭐ | Medium |
| L3 | 416 | [Partition Equal Subset Sum](https://leetcode.com/problems/partition-equal-subset-sum/) ⭐ | Medium |
| L3 | 377 | [Combination Sum IV](https://leetcode.com/problems/combination-sum-iv/) | Medium |
| L3 | 279 | [Perfect Squares](https://leetcode.com/problems/perfect-squares/) | Medium |
| L3 | 343 | [Integer Break](https://leetcode.com/problems/integer-break/) | Medium |

## Intervals

Prerequisites: Heap / Priority Queue

| Level | # | Problem | Difficulty |
|---|---|---|---|
| L0 | kata | `go/katas/intervals` + `swift/Sources/Katas` (sorting by start, overlap test) | Kata |
| L1 | 252 | [Meeting Rooms](https://leetcode.com/problems/meeting-rooms/) ⭐ 🔒 | Easy |
| L2 | 57 | [Insert Interval](https://leetcode.com/problems/insert-interval/) ⭐ | Medium |
| L2 | 56 | [Merge Intervals](https://leetcode.com/problems/merge-intervals/) ⭐ | Medium |
| L3 | 435 | [Non-overlapping Intervals](https://leetcode.com/problems/non-overlapping-intervals/) ⭐ | Medium |
| L3 | 253 | [Meeting Rooms II](https://leetcode.com/problems/meeting-rooms-ii/) ⭐ 🔒 | Medium |
| L4 | 2402 | [Meeting Rooms III](https://leetcode.com/problems/meeting-rooms-iii/) | Hard |
| L4 | 1851 | [Minimum Interval to Include Each Query](https://leetcode.com/problems/minimum-interval-to-include-each-query/) ⭐ | Hard |

## Greedy

Prerequisites: Heap / Priority Queue

| Level | # | Problem | Difficulty |
|---|---|---|---|
| L0 | kata | `go/katas/greedy` + `swift/Sources/Katas` (sort, then take the best local choice) | Kata |
| L1 | 860 | [Lemonade Change](https://leetcode.com/problems/lemonade-change/) | Easy |
| L2 | 53 | [Maximum Subarray](https://leetcode.com/problems/maximum-subarray/) ⭐ | Medium |
| L2 | 918 | [Maximum Sum Circular Subarray](https://leetcode.com/problems/maximum-sum-circular-subarray/) | Medium |
| L2 | 978 | [Longest Turbulent Subarray](https://leetcode.com/problems/longest-turbulent-subarray/) | Medium |
| L2 | 55 | [Jump Game](https://leetcode.com/problems/jump-game/) ⭐ | Medium |
| L2 | 45 | [Jump Game II](https://leetcode.com/problems/jump-game-ii/) ⭐ | Medium |
| L2 | 1871 | [Jump Game VII](https://leetcode.com/problems/jump-game-vii/) | Medium |
| L3 | 134 | [Gas Station](https://leetcode.com/problems/gas-station/) ⭐ | Medium |
| L3 | 846 | [Hand of Straights](https://leetcode.com/problems/hand-of-straights/) ⭐ | Medium |
| L3 | 649 | [Dota2 Senate](https://leetcode.com/problems/dota2-senate/) | Medium |
| L3 | 1899 | [Merge Triplets to Form Target Triplet](https://leetcode.com/problems/merge-triplets-to-form-target-triplet/) ⭐ | Medium |
| L3 | 763 | [Partition Labels](https://leetcode.com/problems/partition-labels/) ⭐ | Medium |
| L3 | 678 | [Valid Parenthesis String](https://leetcode.com/problems/valid-parenthesis-string/) ⭐ | Medium |
| L4 | 135 | [Candy](https://leetcode.com/problems/candy/) | Hard |

## Advanced Graphs

Prerequisites: Heap / Priority Queue, Graphs

| Level | # | Problem | Difficulty |
|---|---|---|---|
| L0 | kata | `go/katas/advanced_graphs` + `swift/Sources/Katas` (Dijkstra with a priority queue) | Kata |
| L2 | 1631 | [Path With Minimum Effort](https://leetcode.com/problems/path-with-minimum-effort/) | Medium |
| L2 | 743 | [Network Delay Time](https://leetcode.com/problems/network-delay-time/) ⭐ | Medium |
| L3 | 1584 | [Min Cost to Connect All Points](https://leetcode.com/problems/min-cost-to-connect-all-points/) ⭐ | Medium |
| L3 | 787 | [Cheapest Flights Within K Stops](https://leetcode.com/problems/cheapest-flights-within-k-stops/) ⭐ | Medium |
| L4 | 332 | [Reconstruct Itinerary](https://leetcode.com/problems/reconstruct-itinerary/) ⭐ | Hard |
| L4 | 778 | [Swim in Rising Water](https://leetcode.com/problems/swim-in-rising-water/) ⭐ | Hard |
| L4 | 269 | [Alien Dictionary](https://leetcode.com/problems/alien-dictionary/) ⭐ 🔒 | Hard |
| L4 | 1489 | [Find Critical and Pseudo-Critical Edges in Minimum Spanning Tree](https://leetcode.com/problems/find-critical-and-pseudo-critical-edges-in-minimum-spanning-tree/) | Hard |
| L4 | 2392 | [Build a Matrix With Conditions](https://leetcode.com/problems/build-a-matrix-with-conditions/) | Hard |
| L4 | 2709 | [Greatest Common Divisor Traversal](https://leetcode.com/problems/greatest-common-divisor-traversal/) | Hard |

## 2-D Dynamic Programming

Prerequisites: Graphs, 1-D Dynamic Programming

| Level | # | Problem | Difficulty |
|---|---|---|---|
| L0 | kata | `go/katas/dp_2d` + `swift/Sources/Katas` (a 2-D table and its base cases) | Kata |
| L2 | 62 | [Unique Paths](https://leetcode.com/problems/unique-paths/) ⭐ | Medium |
| L2 | 63 | [Unique Paths II](https://leetcode.com/problems/unique-paths-ii/) | Medium |
| L2 | 64 | [Minimum Path Sum](https://leetcode.com/problems/minimum-path-sum/) | Medium |
| L2 | 1143 | [Longest Common Subsequence](https://leetcode.com/problems/longest-common-subsequence/) ⭐ | Medium |
| L2 | 1049 | [Last Stone Weight II](https://leetcode.com/problems/last-stone-weight-ii/) | Medium |
| L2 | 309 | [Best Time to Buy and Sell Stock with Cooldown](https://leetcode.com/problems/best-time-to-buy-and-sell-stock-with-cooldown/) ⭐ | Medium |
| L3 | 518 | [Coin Change II](https://leetcode.com/problems/coin-change-ii/) ⭐ | Medium |
| L3 | 494 | [Target Sum](https://leetcode.com/problems/target-sum/) ⭐ | Medium |
| L3 | 97 | [Interleaving String](https://leetcode.com/problems/interleaving-string/) ⭐ | Medium |
| L3 | 877 | [Stone Game](https://leetcode.com/problems/stone-game/) | Medium |
| L3 | 1140 | [Stone Game II](https://leetcode.com/problems/stone-game-ii/) | Medium |
| L3 | 72 | [Edit Distance](https://leetcode.com/problems/edit-distance/) ⭐ | Medium |
| L4 | 1406 | [Stone Game III](https://leetcode.com/problems/stone-game-iii/) | Hard |
| L4 | 329 | [Longest Increasing Path in a Matrix](https://leetcode.com/problems/longest-increasing-path-in-a-matrix/) ⭐ | Hard |
| L4 | 115 | [Distinct Subsequences](https://leetcode.com/problems/distinct-subsequences/) ⭐ | Hard |
| L4 | 312 | [Burst Balloons](https://leetcode.com/problems/burst-balloons/) ⭐ | Hard |
| L4 | 10 | [Regular Expression Matching](https://leetcode.com/problems/regular-expression-matching/) ⭐ | Hard |

## Bit Manipulation

Prerequisites: 1-D Dynamic Programming

| Level | # | Problem | Difficulty |
|---|---|---|---|
| L0 | kata | `go/katas/bit_manipulation` + `swift/Sources/Katas` (masks, shifts, popcount) | Kata |
| L1 | 136 | [Single Number](https://leetcode.com/problems/single-number/) ⭐ | Easy |
| L1 | 191 | [Number of 1 Bits](https://leetcode.com/problems/number-of-1-bits/) ⭐ | Easy |
| L1 | 338 | [Counting Bits](https://leetcode.com/problems/counting-bits/) ⭐ | Easy |
| L1 | 67 | [Add Binary](https://leetcode.com/problems/add-binary/) | Easy |
| L1 | 190 | [Reverse Bits](https://leetcode.com/problems/reverse-bits/) ⭐ | Easy |
| L1 | 268 | [Missing Number](https://leetcode.com/problems/missing-number/) ⭐ | Easy |
| L2 | 371 | [Sum of Two Integers](https://leetcode.com/problems/sum-of-two-integers/) ⭐ | Medium |
| L2 | 7 | [Reverse Integer](https://leetcode.com/problems/reverse-integer/) ⭐ | Medium |
| L3 | 201 | [Bitwise AND of Numbers Range](https://leetcode.com/problems/bitwise-and-of-numbers-range/) | Medium |

## Math & Geometry

Prerequisites: Bit Manipulation

| Level | # | Problem | Difficulty |
|---|---|---|---|
| L0 | kata | `go/katas/math_geometry` + `swift/Sources/Katas` (gcd, digit loops, matrix index tricks) | Kata |
| L1 | 168 | [Excel Sheet Column Title](https://leetcode.com/problems/excel-sheet-column-title/) | Easy |
| L1 | 1071 | [Greatest Common Divisor of Strings](https://leetcode.com/problems/greatest-common-divisor-of-strings/) | Easy |
| L1 | 867 | [Transpose Matrix](https://leetcode.com/problems/transpose-matrix/) | Easy |
| L1 | 202 | [Happy Number](https://leetcode.com/problems/happy-number/) ⭐ | Easy |
| L1 | 66 | [Plus One](https://leetcode.com/problems/plus-one/) ⭐ | Easy |
| L1 | 13 | [Roman to Integer](https://leetcode.com/problems/roman-to-integer/) | Easy |
| L2 | 2807 | [Insert Greatest Common Divisors in Linked List](https://leetcode.com/problems/insert-greatest-common-divisors-in-linked-list/) | Medium |
| L2 | 48 | [Rotate Image](https://leetcode.com/problems/rotate-image/) ⭐ | Medium |
| L2 | 54 | [Spiral Matrix](https://leetcode.com/problems/spiral-matrix/) ⭐ | Medium |
| L2 | 73 | [Set Matrix Zeroes](https://leetcode.com/problems/set-matrix-zeroes/) ⭐ | Medium |
| L3 | 50 | [Pow(x, n)](https://leetcode.com/problems/powx-n/) ⭐ | Medium |
| L3 | 43 | [Multiply Strings](https://leetcode.com/problems/multiply-strings/) ⭐ | Medium |
| L3 | 2013 | [Detect Squares](https://leetcode.com/problems/detect-squares/) ⭐ | Medium |
