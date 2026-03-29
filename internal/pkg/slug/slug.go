// Package slug provides URL-safe slug generation and validation for categories.
package slug

import (
	"crypto/rand"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

const (
	// MaxLength is the maximum allowed length for a slug (VARCHAR(255)).
	MaxLength = 255

	// collisionSuffixLength is the number of random characters appended on collision.
	collisionSuffixLength = 4

	// collisionSuffixCharset is the character set for random suffix generation.
	collisionSuffixCharset = "abcdefghijklmnopqrstuvwxyz0123456789"
)

// slugPattern validates that a slug contains only lowercase alphanumeric characters and hyphens,
// with no leading or trailing hyphens, and is 1-255 characters long.
var slugPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

// multipleHyphens matches two or more consecutive hyphens.
var multipleHyphens = regexp.MustCompile(`-{2,}`)

// nonAlphanumeric matches characters that are not lowercase letters, digits, spaces, or hyphens.
var nonAlphanumeric = regexp.MustCompile(`[^a-z0-9\s-]+`)

// spaces matches one or more whitespace characters.
var spaces = regexp.MustCompile(`\s+`)

// Generate creates a URL-safe slug from the given text.
// The algorithm:
//  1. Normalize Unicode (NFD) and strip non-ASCII marks (accents: "Café" → "Cafe")
//  2. Convert to lowercase
//  3. Remove non-alphanumeric characters (except spaces and hyphens)
//  4. Replace spaces with hyphens
//  5. Collapse multiple consecutive hyphens to a single hyphen
//  6. Trim leading/trailing hyphens
//  7. Truncate to MaxLength at the nearest hyphen boundary
//
// Returns an empty string if the input produces no valid characters.
func Generate(text string) string {
	if text == "" {
		return ""
	}

	// Step 1: Unicode normalization - decompose and strip combining marks
	// This converts "Café" to "Cafe" by removing accent marks
	t := transform.Chain(norm.NFD, transform.RemoveFunc(isMn), norm.NFC)
	result, _, err := transform.String(t, text)
	if err != nil {
		// Fallback: use original text if transform fails
		result = text
	}

	// Step 2: Lowercase
	result = strings.ToLower(result)

	// Step 3: Strip non-alphanumeric characters (except spaces and hyphens)
	result = nonAlphanumeric.ReplaceAllString(result, "")

	// Step 4: Replace spaces with hyphens
	result = spaces.ReplaceAllString(result, "-")

	// Step 5: Collapse multiple consecutive hyphens
	result = multipleHyphens.ReplaceAllString(result, "-")

	// Step 6: Trim leading/trailing hyphens
	result = strings.Trim(result, "-")

	// Step 7: Truncate at hyphen boundary if exceeds MaxLength
	if len(result) > MaxLength {
		result = truncateAtHyphen(result, MaxLength)
	}

	return result
}

// ValidateSlug checks if the given slug follows the required format:
//   - Lowercase alphanumeric characters and hyphens only
//   - No leading or trailing hyphens
//   - 1-255 characters long
//
// Returns true if the slug is valid.
func ValidateSlug(slug string) bool {
	if slug == "" || len(slug) > MaxLength {
		return false
	}
	return slugPattern.MatchString(slug)
}

// CollisionSuffix generates a random alphanumeric suffix for collision avoidance.
// Returns a string like "-a7x9" (hyphen + 4 random characters).
func CollisionSuffix() string {
	b := make([]byte, collisionSuffixLength)
	for i := range b {
		n, err := randomInt(len(collisionSuffixCharset))
		if err != nil {
			// Fallback: use index-based suffix if crypto/rand fails
			b[i] = collisionSuffixCharset[i%len(collisionSuffixCharset)]
			continue
		}
		b[i] = collisionSuffixCharset[n]
	}
	return "-" + string(b)
}

// isMn reports whether the rune is a non-spacing mark (Unicode category Mn).
// Used to strip accent marks during Unicode normalization.
func isMn(r rune) bool {
	return unicode.Is(unicode.Mn, r)
}

// truncateAtHyphen truncates s to maxLen characters at the nearest hyphen boundary.
// If no hyphen is found within a reasonable range, it performs a hard truncation.
func truncateAtHyphen(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}

	truncated := s[:maxLen]

	// Find the last hyphen in the truncated portion
	lastHyphen := strings.LastIndex(truncated, "-")
	if lastHyphen > 0 {
		// Truncate at the hyphen boundary to preserve word integrity
		return truncated[:lastHyphen]
	}

	// No hyphen found - return hard truncation (shouldn't happen with proper input)
	return strings.TrimRight(truncated, "-")
}

// randomInt returns a cryptographically secure random integer in [0, max).
func randomInt(max int) (int, error) {
	b := make([]byte, 1)
	_, err := rand.Read(b)
	if err != nil {
		return 0, err
	}
	return int(b[0]) % max, nil
}
