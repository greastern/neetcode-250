#!/usr/bin/env python3
"""Generates curriculum/curriculum.json and ROADMAP.md.

Source of the problem list: the NeetCode 250 as listed on neetcode.io
(249 problems were public when this was generated). If NeetCode changes the
list, edit PATTERNS below and re-run:  python3 tools/gen_curriculum.py
"""
import json, os, re

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))

# (id, name, prerequisites, easy, medium, hard)
# Each problem: (leetcode_number, title). Order inside a difficulty = NeetCode order
# (each problem builds on the previous one).
PATTERNS = [
    ("arrays-hashing", "Arrays & Hashing", [],
     [(1929, "Concatenation of Array"), (217, "Contains Duplicate"), (242, "Valid Anagram"), (1, "Two Sum"),
      (14, "Longest Common Prefix"), (27, "Remove Element"), (169, "Majority Element"), (705, "Design HashSet"),
      (706, "Design HashMap")],
     [(49, "Group Anagrams"), (912, "Sort an Array"), (75, "Sort Colors"), (347, "Top K Frequent Elements"),
      (271, "Encode and Decode Strings"), (304, "Range Sum Query 2D - Immutable"), (238, "Product of Array Except Self"),
      (36, "Valid Sudoku"), (128, "Longest Consecutive Sequence"), (122, "Best Time to Buy and Sell Stock II"),
      (229, "Majority Element II"), (560, "Subarray Sum Equals K")],
     [(41, "First Missing Positive")]),
    ("two-pointers", "Two Pointers", ["arrays-hashing"],
     [(344, "Reverse String"), (125, "Valid Palindrome"), (680, "Valid Palindrome II"), (1768, "Merge Strings Alternately"),
      (88, "Merge Sorted Array"), (26, "Remove Duplicates from Sorted Array")],
     [(167, "Two Sum II - Input Array Is Sorted"), (15, "3Sum"), (18, "4Sum"), (189, "Rotate Array"),
      (11, "Container With Most Water"), (881, "Boats to Save People")],
     [(42, "Trapping Rain Water")]),
    ("stack", "Stack", ["arrays-hashing"],
     [(682, "Baseball Game"), (20, "Valid Parentheses"), (225, "Implement Stack using Queues"), (232, "Implement Queue using Stacks")],
     [(155, "Min Stack"), (150, "Evaluate Reverse Polish Notation"), (735, "Asteroid Collision"), (739, "Daily Temperatures"),
      (901, "Online Stock Span"), (853, "Car Fleet"), (71, "Simplify Path"), (394, "Decode String")],
     [(895, "Maximum Frequency Stack"), (84, "Largest Rectangle in Histogram")]),
    ("binary-search", "Binary Search", ["two-pointers"],
     [(704, "Binary Search"), (35, "Search Insert Position"), (374, "Guess Number Higher or Lower"), (69, "Sqrt(x)")],
     [(74, "Search a 2D Matrix"), (875, "Koko Eating Bananas"), (1011, "Capacity To Ship Packages Within D Days"),
      (153, "Find Minimum in Rotated Sorted Array"), (33, "Search in Rotated Sorted Array"),
      (81, "Search in Rotated Sorted Array II"), (981, "Time Based Key-Value Store")],
     [(410, "Split Array Largest Sum"), (4, "Median of Two Sorted Arrays"), (1095, "Find in Mountain Array")]),
    ("sliding-window", "Sliding Window", ["two-pointers"],
     [(219, "Contains Duplicate II"), (121, "Best Time to Buy and Sell Stock")],
     [(3, "Longest Substring Without Repeating Characters"), (424, "Longest Repeating Character Replacement"),
      (567, "Permutation in String"), (209, "Minimum Size Subarray Sum"), (658, "Find K Closest Elements")],
     [(76, "Minimum Window Substring"), (239, "Sliding Window Maximum")]),
    ("linked-list", "Linked List", ["two-pointers"],
     [(206, "Reverse Linked List"), (21, "Merge Two Sorted Lists"), (141, "Linked List Cycle")],
     [(143, "Reorder List"), (19, "Remove Nth Node From End of List"), (138, "Copy List with Random Pointer"),
      (2, "Add Two Numbers"), (287, "Find the Duplicate Number"), (92, "Reverse Linked List II"),
      (622, "Design Circular Queue"), (146, "LRU Cache")],
     [(460, "LFU Cache"), (23, "Merge k Sorted Lists"), (25, "Reverse Nodes in k-Group")]),
    ("trees", "Trees", ["binary-search", "linked-list"],
     [(94, "Binary Tree Inorder Traversal"), (144, "Binary Tree Preorder Traversal"), (145, "Binary Tree Postorder Traversal"),
      (226, "Invert Binary Tree"), (104, "Maximum Depth of Binary Tree"), (543, "Diameter of Binary Tree"),
      (110, "Balanced Binary Tree"), (100, "Same Tree"), (572, "Subtree of Another Tree")],
     [(235, "Lowest Common Ancestor of a Binary Search Tree"), (701, "Insert into a Binary Search Tree"),
      (450, "Delete Node in a BST"), (102, "Binary Tree Level Order Traversal"), (199, "Binary Tree Right Side View"),
      (427, "Construct Quad Tree"), (1448, "Count Good Nodes in Binary Tree"), (98, "Validate Binary Search Tree"),
      (230, "Kth Smallest Element in a BST"), (105, "Construct Binary Tree from Preorder and Inorder Traversal"),
      (337, "House Robber III"), (1325, "Delete Leaves With a Given Value")],
     [(124, "Binary Tree Maximum Path Sum"), (297, "Serialize and Deserialize Binary Tree")]),
    ("tries", "Tries", ["trees"],
     [],
     [(208, "Implement Trie (Prefix Tree)"), (211, "Design Add and Search Words Data Structure"),
      (2707, "Extra Characters in a String")],
     [(212, "Word Search II")]),
    ("heap", "Heap / Priority Queue", ["trees"],
     [(703, "Kth Largest Element in a Stream"), (1046, "Last Stone Weight")],
     [(973, "K Closest Points to Origin"), (215, "Kth Largest Element in an Array"), (621, "Task Scheduler"),
      (355, "Design Twitter"), (1834, "Single-Threaded CPU"), (767, "Reorganize String"), (1405, "Longest Happy String"),
      (1094, "Car Pooling")],
     [(295, "Find Median from Data Stream"), (502, "IPO")]),
    ("backtracking", "Backtracking", ["trees"],
     [(1863, "Sum of All Subset XOR Totals")],
     [(78, "Subsets"), (39, "Combination Sum"), (40, "Combination Sum II"), (77, "Combinations"), (46, "Permutations"),
      (90, "Subsets II"), (47, "Permutations II"), (22, "Generate Parentheses"), (79, "Word Search"),
      (131, "Palindrome Partitioning"), (17, "Letter Combinations of a Phone Number"), (473, "Matchsticks to Square"),
      (698, "Partition to K Equal Sum Subsets")],
     [(51, "N-Queens"), (52, "N-Queens II"), (140, "Word Break II")]),
    ("graphs", "Graphs", ["backtracking"],
     [(463, "Island Perimeter"), (953, "Verifying an Alien Dictionary"), (997, "Find the Town Judge")],
     [(200, "Number of Islands"), (695, "Max Area of Island"), (133, "Clone Graph"), (286, "Walls and Gates"),
      (994, "Rotting Oranges"), (417, "Pacific Atlantic Water Flow"), (130, "Surrounded Regions"), (752, "Open the Lock"),
      (207, "Course Schedule"), (210, "Course Schedule II"), (261, "Graph Valid Tree"), (1462, "Course Schedule IV"),
      (323, "Number of Connected Components in an Undirected Graph"), (684, "Redundant Connection"),
      (721, "Accounts Merge"), (399, "Evaluate Division"), (310, "Minimum Height Trees")],
     [(127, "Word Ladder")]),
    ("dp-1d", "1-D Dynamic Programming", ["backtracking"],
     [(70, "Climbing Stairs"), (746, "Min Cost Climbing Stairs"), (1137, "N-th Tribonacci Number")],
     [(198, "House Robber"), (213, "House Robber II"), (5, "Longest Palindromic Substring"), (647, "Palindromic Substrings"),
      (91, "Decode Ways"), (322, "Coin Change"), (152, "Maximum Product Subarray"), (139, "Word Break"),
      (300, "Longest Increasing Subsequence"), (416, "Partition Equal Subset Sum"), (377, "Combination Sum IV"),
      (279, "Perfect Squares"), (343, "Integer Break")],
     []),
    ("intervals", "Intervals", ["heap"],
     [(252, "Meeting Rooms")],
     [(57, "Insert Interval"), (56, "Merge Intervals"), (435, "Non-overlapping Intervals"), (253, "Meeting Rooms II")],
     [(2402, "Meeting Rooms III"), (1851, "Minimum Interval to Include Each Query")]),
    ("greedy", "Greedy", ["heap"],
     [(860, "Lemonade Change")],
     [(53, "Maximum Subarray"), (918, "Maximum Sum Circular Subarray"), (978, "Longest Turbulent Subarray"),
      (55, "Jump Game"), (45, "Jump Game II"), (1871, "Jump Game VII"), (134, "Gas Station"), (846, "Hand of Straights"),
      (649, "Dota2 Senate"), (1899, "Merge Triplets to Form Target Triplet"), (763, "Partition Labels"),
      (678, "Valid Parenthesis String")],
     [(135, "Candy")]),
    ("advanced-graphs", "Advanced Graphs", ["heap", "graphs"],
     [],
     [(1631, "Path With Minimum Effort"), (743, "Network Delay Time"), (1584, "Min Cost to Connect All Points"),
      (787, "Cheapest Flights Within K Stops")],
     [(332, "Reconstruct Itinerary"), (778, "Swim in Rising Water"), (269, "Alien Dictionary"),
      (1489, "Find Critical and Pseudo-Critical Edges in Minimum Spanning Tree"), (2392, "Build a Matrix With Conditions"),
      (2709, "Greatest Common Divisor Traversal")]),
    ("dp-2d", "2-D Dynamic Programming", ["graphs", "dp-1d"],
     [],
     [(62, "Unique Paths"), (63, "Unique Paths II"), (64, "Minimum Path Sum"), (1143, "Longest Common Subsequence"),
      (1049, "Last Stone Weight II"), (309, "Best Time to Buy and Sell Stock with Cooldown"), (518, "Coin Change II"),
      (494, "Target Sum"), (97, "Interleaving String"), (877, "Stone Game"), (1140, "Stone Game II"), (72, "Edit Distance")],
     [(1406, "Stone Game III"), (329, "Longest Increasing Path in a Matrix"), (115, "Distinct Subsequences"),
      (312, "Burst Balloons"), (10, "Regular Expression Matching")]),
    ("bit-manipulation", "Bit Manipulation", ["dp-1d"],
     [(136, "Single Number"), (191, "Number of 1 Bits"), (338, "Counting Bits"), (67, "Add Binary"),
      (190, "Reverse Bits"), (268, "Missing Number")],
     [(371, "Sum of Two Integers"), (7, "Reverse Integer"), (201, "Bitwise AND of Numbers Range")],
     []),
    ("math-geometry", "Math & Geometry", ["bit-manipulation"],
     [(168, "Excel Sheet Column Title"), (1071, "Greatest Common Divisor of Strings"), (867, "Transpose Matrix"),
      (202, "Happy Number"), (66, "Plus One"), (13, "Roman to Integer")],
     [(2807, "Insert Greatest Common Divisors in Linked List"), (48, "Rotate Image"), (54, "Spiral Matrix"),
      (73, "Set Matrix Zeroes"), (50, "Pow(x, n)"), (43, "Multiply Strings"), (2013, "Detect Squares")],
     []),
]

# The NeetCode 150 subset: highest priority if time is short.
CORE = {217, 242, 1, 49, 347, 271, 238, 36, 128, 125, 167, 15, 11, 42, 121, 3, 424, 567, 76, 239, 20, 155, 150, 22,
        739, 853, 84, 704, 74, 875, 153, 33, 981, 4, 206, 21, 143, 19, 138, 2, 141, 287, 146, 23, 25, 226, 104, 543,
        110, 100, 572, 235, 102, 199, 1448, 98, 230, 105, 124, 297, 208, 211, 212, 703, 1046, 973, 215, 621, 355, 295,
        78, 39, 46, 90, 40, 79, 131, 17, 51, 200, 133, 695, 417, 130, 994, 286, 207, 210, 261, 684, 323, 127, 332,
        1584, 743, 778, 269, 787, 70, 746, 198, 213, 5, 647, 91, 322, 152, 139, 300, 416, 62, 1143, 309, 518, 494, 97,
        329, 115, 72, 312, 10, 53, 55, 45, 134, 846, 1899, 763, 678, 57, 56, 435, 252, 253, 1851, 48, 54, 73, 202, 66,
        50, 43, 2013, 136, 191, 338, 190, 268, 371, 7}

PREMIUM = {271, 286, 261, 323, 252, 253, 269}  # LeetCode Premium; free to practice on neetcode.io

KATA_TOPIC = {
    "arrays-hashing": "maps/dictionaries, counting, de-duplicating",
    "two-pointers": "index arithmetic, swapping in place, strings as bytes/characters",
    "stack": "a generic Stack type (slices in Go, arrays in Swift)",
    "binary-search": "lower bound without off-by-one errors",
    "sliding-window": "fixed-size window sums",
    "linked-list": "pointers/references, building and walking lists",
    "trees": "recursion and BFS with a queue",
    "tries": "nested maps of children, prefix walk",
    "heap": "container/heap in Go; hand-written MinHeap in Swift (Swift has no built-in heap)",
    "backtracking": "choose / explore / un-choose",
    "graphs": "adjacency lists, BFS flood fill on a grid",
    "dp-1d": "memoization vs tabulation",
    "intervals": "sorting by start, overlap test",
    "greedy": "sort, then take the best local choice",
    "advanced-graphs": "Dijkstra with a priority queue",
    "dp-2d": "a 2-D table and its base cases",
    "bit-manipulation": "masks, shifts, popcount",
    "math-geometry": "gcd, digit loops, matrix index tricks",
}

# Company tickets (the "job"). unlock = minimum problems solved, optional pattern rating gate.
TICKETS = [
    ("SHIP-101", "go", "Bug: page 2 of the shipments list skips a shipment", 1, {"minSolved": 5}),
    ("SHIP-102", "go", "Bug: GET of an unknown shipment returns 500, should be 404", 1, {"minSolved": 5}),
    ("SHIP-103", "go", "Bug: data race in the store (go test -race)", 2, {"minSolved": 12}),
    ("SHIP-201", "go", "Feature: enforce shipment status transitions (409 on illegal moves)", 2, {"minSolved": 20}),
    ("SHIP-202", "go", "Feature: search shipments by destination prefix", 2, {"minSolved": 25, "pattern": "tries", "minRating": 1000}),
    ("SHIP-203", "go", "Feature: Idempotency-Key support on POST /shipments", 3, {"minSolved": 35}),
    ("SHIP-301", "go", "Feature: token-bucket rate limiter middleware", 3, {"minSolved": 50, "pattern": "sliding-window", "minRating": 1150}),
    ("SHIP-302", "go", "Feature: LRU cache in front of the slow carrier-rates client", 3, {"minSolved": 60, "pattern": "linked-list", "minRating": 1250}),
    ("SHIP-401", "go", "Feature: fastest route between hubs (Dijkstra)", 4, {"minSolved": 100, "pattern": "advanced-graphs", "minRating": 1000}),
    ("SHIP-402", "go", "Feature: webhook worker pool with retries, backoff and graceful shutdown", 4, {"minSolved": 110}),
    ("SHIP-501", "go", "Staff: design doc to move the store to Postgres with an outbox (no code)", 5, {"minSolved": 150}),
    ("INV-101", "swift", "Bug: cart totals drift by a cent (Double money)", 1, {"minSolved": 8}),
    ("INV-102", "swift", "Bug: editing a copied cart changes the original", 1, {"minSolved": 10}),
    ("INV-103", "swift", "Bug: unknown SKU silently returns 0 instead of throwing", 1, {"minSolved": 12}),
    ("INV-201", "swift", "Feature: decode the warehouse API's snake_case JSON", 2, {"minSolved": 30}),
    ("INV-202", "swift", "Feature: make StockLedger safe for concurrent use (actor)", 3, {"minSolved": 55}),
    ("INV-203", "swift", "Feature: k lowest-stock alert using your MinHeap", 3, {"minSolved": 70, "pattern": "heap", "minRating": 1150}),
    # Front end (SwiftUI) — company/DispatchApp
    ("FE-101", "swift", "Bug: loading page 2 duplicates shipments in the list", 1, {"minSolved": 20}),
    ("FE-102", "swift", "Bug: error banner never clears after a successful retry", 1, {"minSolved": 28}),
    ("FE-103", "swift", "Bug: weights show as 1200.0 kg instead of 1,200 kg", 1, {"minSolved": 35}),
    ("FE-201", "swift", "Feature: pull to refresh resets paging", 2, {"minSolved": 45}),
    ("FE-202", "swift", "Feature: search with 300 ms debounce and stale-result protection", 2, {"minSolved": 60}),
    ("FE-203", "swift", "Feature: optimistic status update with rollback", 3, {"minSolved": 75}),
]
# Spec-only tickets: acceptance criteria are in the TICKETS files; you write the tests.
for _id, _lang, _title, _lvl, _min in [
    ("BE-501", "go", "Structured logging with slog and request IDs", 3, 90), ("BE-502", "go", "Metrics endpoint (RED metrics)", 3, 95),
    ("BE-503", "go", "Cursor pagination", 3, 100), ("BE-504", "go", "API keys and tenant isolation", 3, 105),
    ("BE-505", "go", "Postgres store behind an interface (Docker Compose)", 4, 115), ("BE-506", "go", "Server timeouts and graceful shutdown", 3, 120),
    ("BE-507", "go", "OpenAPI spec plus a contract test", 3, 125), ("BE-508", "go", "Sign webhooks with HMAC", 3, 130),
    ("BE-509", "go", "Streaming CSV import endpoint", 3, 135), ("BE-510", "go", "Dockerfile and a deploy pipeline", 3, 140),
    ("BE-511", "go", "gRPC endpoint for GetShipment", 4, 150), ("BE-512", "go", "ETag caching on GET", 3, 155),
    ("BE-513", "go", "Load test and fix the first bottleneck", 4, 165), ("BE-514", "go", "Feature flags", 3, 170),
    ("BE-515", "go", "Background ETA recomputation job", 4, 180), ("BE-516", "go", "Audit log", 3, 190),
    ("FE-301", "swift", "Offline cache with a stale banner", 3, 90), ("FE-302", "swift", "Accessibility pass (VoiceOver, Dynamic Type)", 2, 95),
    ("FE-303", "swift", "Shipment detail with status timeline", 3, 100), ("FE-304", "swift", "Settings screen with @AppStorage", 2, 105),
    ("FE-305", "swift", "Handle a push notification that deep links to a shipment", 4, 115), ("FE-306", "swift", "Home screen widget", 4, 125),
    ("FE-307", "swift", "Snapshot or UI tests for the list", 3, 130), ("FE-308", "swift", "Localization", 2, 140),
    ("FE-309", "swift", "Design tokens and dark mode", 3, 150), ("FE-310", "swift", "Networking layer with token refresh in an actor", 4, 160),
    ("FE-311", "swift", "Performance: 10,000 rows without jank", 4, 170), ("FE-312", "swift", "New shipment form with validation", 2, 175),
    ("FE-313", "swift", "Map of the shipment route (MapKit)", 3, 180), ("FE-314", "swift", "Image attachments with downsampling", 4, 190),
    ("FE-315", "swift", "Modularise the app into Swift packages", 4, 200)]:
    TICKETS.append((_id, _lang, "Spec: " + _title, _lvl, {"minSolved": _min}))

_cat = json.load(open(os.path.join(ROOT, "ai", "data", "designs.json")))
_min_by_level = {0: 0, 1: 15, 2: 30, 3: 60, 4: 100, 5: 150, 6: 190}
DESIGNS = [(d["id"], f"{d['title']} ({d['track']})", d["level"], {"minSolved": _min_by_level[d["level"]]}) for d in _cat]


def slugify(title):
    s = title.lower()
    s = re.sub(r"[(),'.]", "", s)
    s = re.sub(r"[^a-z0-9]+", "-", s).strip("-")
    return s


def lerp(a, b, i, n):
    return round(a if n <= 1 else a + (b - a) * i / (n - 1))


def build():
    items, patterns = [], []
    for pid, name, prereqs, easy, med, hard in PATTERNS:
        patterns.append({"id": pid, "name": name, "prereqs": prereqs, "katTopic": KATA_TOPIC[pid]})
        items.append({"id": "kata-" + pid, "kind": "kata", "pattern": pid, "title": f"{name} kata: {KATA_TOPIC[pid]}",
                      "level": 0, "difficulty": "Kata", "rating": 800, "core": True})
        half = (len(med) + 1) // 2
        groups = [("Easy", easy, 950, 1100), ("Medium", med, 1150, 1500), ("Hard", hard, 1600, 1800)]
        for diff, probs, lo, hi in groups:
            for i, (num, title) in enumerate(probs):
                level = {"Easy": 1, "Hard": 4}.get(diff) or (2 if i < half else 3)
                slug = slugify(title)
                items.append({
                    "id": f"lc{num}", "kind": "problem", "pattern": pid, "number": num, "title": title,
                    "slug": slug, "difficulty": diff, "level": level, "rating": lerp(lo, hi, i, len(probs)),
                    "core": num in CORE, "premium": num in PREMIUM,
                    "url": f"https://leetcode.com/problems/{slug}/",
                })
    for tid, lang, title, level, unlock in TICKETS:
        items.append({"id": tid, "kind": "ticket", "lang": lang, "title": title, "level": level, "unlock": unlock})
    for sid, title, level, unlock in DESIGNS:
        items.append({"id": sid, "kind": "design", "title": title, "level": level, "unlock": unlock})
    return {"patterns": patterns, "items": items}


def roadmap(cur):
    probs = [i for i in cur["items"] if i["kind"] == "problem"]
    out = ["# Roadmap: the NeetCode 250 as a ladder", "",
           f"{len(probs)} problems in 18 patterns. ⭐ = also in the NeetCode 150 (do these first if time is short). "
           "🔒 = LeetCode Premium (free to practice on neetcode.io).", "",
           "**Levels:** L0 kata (language mechanics, in this repo) → L1 Easy → L2 Medium (first half) → "
           "L3 Medium (second half) → L4 Hard. Inside a level, go top to bottom: NeetCode ordered them so each one "
           "builds on the one before.", "",
           "Don't work through this file by hand. Run `go run ./coach today` and it picks from this list based on how "
           "you're doing. This file is the map.", "",
           "Unlock order (NeetCode roadmap): a pattern opens once its prerequisites reach a rating of 1075.", ""]
    for p in cur["patterns"]:
        pre = ", ".join(next(q["name"] for q in cur["patterns"] if q["id"] == r) for r in p["prereqs"]) or "none, start here"
        out += [f"## {p['name']}", "", f"Prerequisites: {pre}", "",
                "| Level | # | Problem | Difficulty |", "|---|---|---|---|",
                f"| L0 | kata | `go/katas/{p['id'].replace('-', '_')}` + `swift/Sources/Katas` ({p['katTopic']}) | Kata |"]
        for it in [i for i in probs if i["pattern"] == p["id"]]:
            mark = (" ⭐" if it["core"] else "") + (" 🔒" if it["premium"] else "")
            out.append(f"| L{it['level']} | {it['number']} | [{it['title']}]({it['url']}){mark} | {it['difficulty']} |")
        out.append("")
    return "\n".join(out)


if __name__ == "__main__":
    cur = build()
    with open(os.path.join(ROOT, "curriculum", "curriculum.json"), "w") as f:
        json.dump(cur, f, indent=1)
    with open(os.path.join(ROOT, "ROADMAP.md"), "w") as f:
        f.write(roadmap(cur))
    n = sum(1 for i in cur["items"] if i["kind"] == "problem")
    print(f"wrote {n} problems, {len(cur['patterns'])} patterns, {len(TICKETS)} tickets, {len(DESIGNS)} designs")
