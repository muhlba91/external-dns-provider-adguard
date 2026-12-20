package logging_test

import (
	"testing"

	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"

	"github.com/muhlba91/external-dns-provider-adguard/cmd/webhook/init/logging"
)

func TestInit(t *testing.T) {
	cases := []struct {
		name          string
		level         string
		format        string
		expectedLevel log.Level
		expectText    bool
	}{
		{
			name:          "defaults to info json",
			expectedLevel: log.InfoLevel,
			expectText:    false,
		},
		{
			name:          "text format and uppercase debug level",
			level:         "DEBUG",
			format:        "text",
			expectedLevel: log.DebugLevel,
			expectText:    true,
		},
		{
			name:          "mixed case text format and warn level",
			level:         "warn",
			format:        "Text",
			expectedLevel: log.WarnLevel,
			expectText:    true,
		},
		{
			name:          "invalid level defaults to info",
			level:         "not-a-level",
			format:        "json",
			expectedLevel: log.InfoLevel,
			expectText:    false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("LOG_LEVEL", tc.level)
			t.Setenv("LOG_FORMAT", tc.format)

			logging.Init()

			assert.Equal(t, tc.expectedLevel, log.GetLevel())
			if tc.expectText {
				assert.IsType(t, &log.TextFormatter{}, log.StandardLogger().Formatter)
			} else {
				assert.IsType(t, &log.JSONFormatter{}, log.StandardLogger().Formatter)
			}
		})
	}
}
