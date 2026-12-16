package ticket

// initialPriority menentukan prioritas awal aduan dari dampak pilihan pelapor.
func initialPriority(impact string) (string, bool) {
	switch impact {
	case "app_unusable":
		return "urgent", true
	case "partial_issue":
		return "medium", true
	case "question_or_suggestion":
		return "low", true
	}
	return "", false
}