package similartext

// Similarity returns normalized Levenshtein similarity for caller-normalized text.
func Similarity(left, right string) float64 {
	a, b := []rune(left), []rune(right)
	if len(a) == 0 && len(b) == 0 {
		return 1
	}
	if len(a) < len(b) {
		a, b = b, a
	}
	previous := make([]int, len(b)+1)
	for j := range previous {
		previous[j] = j
	}
	for i, leftRune := range a {
		diagonal := previous[0]
		previous[0] = i + 1
		for j, rightRune := range b {
			top := previous[j+1]
			cost := 0
			if leftRune != rightRune {
				cost = 1
			}
			previous[j+1] = min(top+1, previous[j]+1, diagonal+cost)
			diagonal = top
		}
	}
	return 1 - float64(previous[len(b)])/float64(len(a))
}
