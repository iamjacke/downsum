package ytdlp

// buildArgs constructs the yt-dlp argument slice for subtitle-only downloads.
// It is a pure function with no exec dependency so it can be tested without
// a real yt-dlp binary.
//
// Subtitle language priority: manual/human first, auto-generated as fallback.
// Languages are ordered by global usage share; "auto" lets yt-dlp pick whatever
// is available when none of the explicit codes match.
func buildArgs(videoURL, outTemplate, cookiesFile, proxyURL string) []string {
	args := []string{
		"--write-subs",
		"--write-auto-subs",
		"--skip-download",
		"--sub-format", "srt/vtt/best",
		"--sub-langs", "en,ru,uk,de,fr,es,pt,zh,ja,ko,ar,he,auto",
		"--convert-subs", "srt",
		"--no-playlist",
		"--quiet",
		"--no-warnings",
		"--print", "%(title)s",
		"--output", outTemplate,
	}

	if cookiesFile != "" {
		args = append(args, "--cookies", cookiesFile)
	}

	if proxyURL != "" {
		args = append(args, "--proxy", proxyURL)
	}

	args = append(args, videoURL)

	return args
}
