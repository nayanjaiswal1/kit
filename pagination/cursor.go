package pagination

import (
	"encoding/base64"
	"fmt"
	"strings"
	"time"
)

func EncodeCursor(createdAt time.Time, id string) string {
	raw := fmt.Sprintf("%d:%s", createdAt.UnixMicro(), id)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func DecodeCursor(cursor, prefix string) (time.Time, string, error) {
	if cursor == "" {
		return time.Time{}, "", nil
	}
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return time.Time{}, "", fmt.Errorf("%s: decode cursor: base64: %w", prefix, err)
	}
	parts := strings.SplitN(string(b), ":", 2)
	if len(parts) != 2 {
		return time.Time{}, "", fmt.Errorf("%s: decode cursor: invalid format", prefix)
	}
	var micro int64
	if _, err := fmt.Sscanf(parts[0], "%d", &micro); err != nil {
		return time.Time{}, "", fmt.Errorf("%s: decode cursor: parse timestamp: %w", prefix, err)
	}
	return time.UnixMicro(micro), parts[1], nil
}
