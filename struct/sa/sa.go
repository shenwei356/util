package sa

// SuffixArray returns the starting offsets of all nonempty suffixes in
// lexicographic byte order. It uses O(n) space and O(n log n) time.
func SuffixArray(s []byte) []int {
	n := len(s)
	order := make([]int, n)
	if n < 2 {
		return order
	}

	ranks, nextRanks := make([]int, n), make([]int, n)
	candidates := make([]int, n)
	const byteValues = 256
	buckets := make([]int, max(byteValues, n))
	for i, b := range s {
		ranks[i] = int(b)
		candidates[i] = i
	}
	sortByRank(order, candidates, ranks, buckets[:byteValues])

	classes := byteValues
	for width := 1; width < n; width *= 2 {
		// The last width suffixes have no second rank. The rest inherit
		// the ordering of their second rank from the previous pass.
		pos := width
		for i := range width {
			candidates[i] = n - width + i
		}
		for _, i := range order {
			if i >= width {
				candidates[pos] = i - width
				pos++
			}
		}
		sortByRank(order, candidates, ranks, buckets[:classes])

		classes = 1
		nextRanks[order[0]] = 0
		for k := 1; k < n; k++ {
			i, j := order[k-1], order[k]
			if ranks[i] != ranks[j] || tailRank(ranks, i+width) != tailRank(ranks, j+width) {
				classes++
			}
			nextRanks[j] = classes - 1
		}
		if classes == n {
			break
		}
		ranks, nextRanks = nextRanks, ranks
	}
	return order
}

// sortByRank is stable so ties retain their ordering by second rank.
func sortByRank(order, candidates, ranks, buckets []int) {
	clear(buckets)
	for _, i := range candidates {
		buckets[ranks[i]]++
	}
	pos := 0
	for rank, count := range buckets {
		buckets[rank] = pos
		pos += count
	}
	for _, i := range candidates {
		rank := ranks[i]
		order[buckets[rank]] = i
		buckets[rank]++
	}
}

func tailRank(ranks []int, i int) int {
	if i >= len(ranks) {
		return -1 // A missing tail sorts before any nonempty tail.
	}
	return ranks[i]
}
