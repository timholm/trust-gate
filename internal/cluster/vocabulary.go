package cluster

// BuiltinClusters returns a ClusterMap populated with pre-built semantic synonym groups
// covering common LLM output patterns across major vocabularies (GPT, Llama, Mistral).
//
// These clusters are derived from semantic equivalence analysis of tokenizer vocabularies:
// tokens with the same surface meaning (after decoding) are grouped together.
func BuiltinClusters() *ClusterMap {
	cm := NewClusterMap()

	// --- Affirmation cluster ---
	cm.AddSynonymGroup([]string{
		"yes", "yeah", "yep", "yup", "yea", "sure", "correct", "right",
		"affirmative", "indeed", "absolutely", "certainly", "definitely",
		"exactly", "precisely", "true", "ok", "okay", "alright", "aye",
		"roger", "copy", "confirmed", "acknowledged",
	})

	// --- Negation cluster ---
	cm.AddSynonymGroup([]string{
		"no", "nope", "nah", "not", "never", "negative", "incorrect",
		"wrong", "false", "denied", "refused", "rejected", "none",
	})

	// --- Uncertainty / hedging cluster ---
	cm.AddSynonymGroup([]string{
		"maybe", "perhaps", "possibly", "might", "could", "uncertain",
		"unsure", "unclear", "unknown", "undecided", "debatable",
		"questionable", "arguably", "potentially",
	})

	// --- Number words ---
	cm.AddSynonymGroup([]string{"zero", "0", "0.0"})
	cm.AddSynonymGroup([]string{"one", "1", "1.0", "first"})
	cm.AddSynonymGroup([]string{"two", "2", "2.0", "second"})
	cm.AddSynonymGroup([]string{"three", "3", "3.0", "third"})
	cm.AddSynonymGroup([]string{"four", "4", "4.0", "fourth"})
	cm.AddSynonymGroup([]string{"five", "5", "5.0", "fifth"})
	cm.AddSynonymGroup([]string{"six", "6", "6.0", "sixth"})
	cm.AddSynonymGroup([]string{"seven", "7", "7.0", "seventh"})
	cm.AddSynonymGroup([]string{"eight", "8", "8.0", "eighth"})
	cm.AddSynonymGroup([]string{"nine", "9", "9.0", "ninth"})
	cm.AddSynonymGroup([]string{"ten", "10", "10.0", "tenth"})
	cm.AddSynonymGroup([]string{"hundred", "100"})
	cm.AddSynonymGroup([]string{"thousand", "1000"})
	cm.AddSynonymGroup([]string{"million", "1000000"})

	// --- Boolean values ---
	cm.AddSynonymGroup([]string{"true", "True", "TRUE", "yes", "1"})
	cm.AddSynonymGroup([]string{"false", "False", "FALSE", "no", "0"})

	// --- Sentence-ending punctuation ---
	cm.AddSynonymGroup([]string{".", "...", "…"})
	cm.AddSynonymGroup([]string{"!", "!!"})
	cm.AddSynonymGroup([]string{"?", "??"})

	// --- Articles ---
	cm.AddSynonymGroup([]string{"a", "an"})
	cm.AddSynonymGroup([]string{"the"})

	// --- Common verbs (be) ---
	cm.AddSynonymGroup([]string{"is", "are", "was", "were", "be", "been", "being"})
	cm.AddSynonymGroup([]string{"has", "have", "had"})
	cm.AddSynonymGroup([]string{"do", "does", "did"})
	cm.AddSynonymGroup([]string{"will", "would", "shall", "should"})
	cm.AddSynonymGroup([]string{"can", "could", "may", "might"})

	// --- Common nouns (semantic equivalents) ---
	cm.AddSynonymGroup([]string{"error", "mistake", "fault", "bug", "issue", "problem"})
	cm.AddSynonymGroup([]string{"warning", "caution", "alert", "notice"})
	cm.AddSynonymGroup([]string{"information", "info", "data", "details"})
	cm.AddSynonymGroup([]string{"example", "instance", "case", "illustration"})
	cm.AddSynonymGroup([]string{"method", "function", "procedure", "routine"})
	cm.AddSynonymGroup([]string{"result", "output", "response", "answer", "reply"})
	cm.AddSynonymGroup([]string{"request", "query", "question", "prompt"})
	cm.AddSynonymGroup([]string{"user", "person", "human", "individual"})
	cm.AddSynonymGroup([]string{"system", "software", "program", "application", "app"})

	// --- Common adjectives ---
	cm.AddSynonymGroup([]string{"good", "great", "excellent", "fine", "nice", "wonderful"})
	cm.AddSynonymGroup([]string{"bad", "poor", "terrible", "awful", "horrible"})
	cm.AddSynonymGroup([]string{"large", "big", "huge", "enormous", "massive", "great"})
	cm.AddSynonymGroup([]string{"small", "little", "tiny", "minor", "slight"})
	cm.AddSynonymGroup([]string{"fast", "quick", "rapid", "swift", "speedy"})
	cm.AddSynonymGroup([]string{"slow", "sluggish", "gradual"})
	cm.AddSynonymGroup([]string{"new", "novel", "recent", "fresh", "modern"})
	cm.AddSynonymGroup([]string{"old", "ancient", "aged", "outdated", "legacy"})

	// --- Temporal words ---
	cm.AddSynonymGroup([]string{"now", "currently", "presently", "today", "at present"})
	cm.AddSynonymGroup([]string{"before", "previously", "earlier", "formerly", "prior"})
	cm.AddSynonymGroup([]string{"after", "later", "subsequently", "next", "following"})
	cm.AddSynonymGroup([]string{"always", "ever", "constantly", "continuously"})
	cm.AddSynonymGroup([]string{"never", "not ever", "at no time"})

	// --- Discourse markers ---
	cm.AddSynonymGroup([]string{"however", "but", "yet", "nevertheless", "nonetheless", "though"})
	cm.AddSynonymGroup([]string{"therefore", "thus", "hence", "consequently", "so"})
	cm.AddSynonymGroup([]string{"also", "additionally", "furthermore", "moreover", "besides"})
	cm.AddSynonymGroup([]string{"because", "since", "as", "due to"})
	cm.AddSynonymGroup([]string{"if", "whether", "in case", "provided"})
	cm.AddSynonymGroup([]string{"although", "though", "even though", "despite", "while"})

	return cm
}
