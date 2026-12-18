package model

func CodexAccountIDs() []ProviderID {
	return []ProviderID{ProviderCodex, ProviderCodex2, ProviderCodex3, ProviderCodex4, ProviderCodex5}
}
func CodexAccountIndex(id ProviderID) int {
	for i, candidate := range CodexAccountIDs() {
		if id == candidate {
			return i + 1
		}
	}
	return 0
}
func IsCodexAccount(id ProviderID) bool { return CodexAccountIndex(id) != 0 }

func GrokAccountIDs() []ProviderID {
	return []ProviderID{ProviderGrok, ProviderGrok2, ProviderGrok3, ProviderGrok4, ProviderGrok5}
}
func GrokAccountIndex(id ProviderID) int {
	for i, candidate := range GrokAccountIDs() {
		if id == candidate {
			return i + 1
		}
	}
	return 0
}
func IsGrokAccount(id ProviderID) bool { return GrokAccountIndex(id) != 0 }

// AccountFamily describes presentation/grouping only. Authentication remains
// provider-specific and persisted IDs keep their existing values.
func AccountFamily(id ProviderID) ProviderID {
	if IsClaudeAccount(id) {
		return ProviderClaude
	}
	if IsCodexAccount(id) {
		return ProviderCodex
	}
	if IsGrokAccount(id) {
		return ProviderGrok
	}
	return ""
}
func AccountIndex(id ProviderID) int {
	if index := ClaudeAccountIndex(id); index != 0 {
		return index
	}
	if index := CodexAccountIndex(id); index != 0 {
		return index
	}
	return GrokAccountIndex(id)
}
