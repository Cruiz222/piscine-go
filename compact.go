package piscine

func Compact(ptr *[]string) int {
	original := *ptr
	compacted := []string{}

	for _, s := range original {
		if s != "" {
			compacted = append(compacted, s)
		}
	}

	*ptr = compacted
	return len(compacted)
}
