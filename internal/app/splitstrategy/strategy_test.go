package splitstrategy

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Abhishek2095/interview/internal/transaction"
)

func TestResolve(t *testing.T) {
	tests := []struct {
		name         string
		splitWay     transaction.SplitWay
		wantErr      bool
		errMsg       string
		wantStrategy interface{}
	}{
		{
			name:         "resolve equal strategy",
			splitWay:     transaction.SplitEqual,
			wantErr:      false,
			wantStrategy: EqualStrategy{},
		},
		{
			name:         "resolve specific strategy",
			splitWay:     transaction.SplitSpecific,
			wantErr:      false,
			wantStrategy: SpecificStrategy{},
		},
		{
			name:         "resolve percentage strategy",
			splitWay:     transaction.SplitPercentage,
			wantErr:      false,
			wantStrategy: PercentageStrategy{},
		},
		{
			name:     "resolve unknown returns error",
			splitWay: "unknown",
			wantErr:  true,
			errMsg:   "unknown split_way: unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			strategy, err := Resolve(tt.splitWay)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
				assert.Nil(t, strategy)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, strategy)
			assert.IsType(t, tt.wantStrategy, strategy)
		})
	}
}
