package types_test

import (
	"testing"

	sdkmath "cosmossdk.io/math"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	"github.com/cosmos/ibc-apps/modules/rate-limiting/v10/testing/simapp/apptesting"
	"github.com/cosmos/ibc-apps/modules/rate-limiting/v10/types"
	"github.com/stretchr/testify/require"
)

func TestValidateBasicNilPercentNoPanic(t *testing.T) {
	apptesting.SetupConfig()
	validAuthority := authtypes.NewModuleAddress(govtypes.ModuleName).String()

	msgAdd := &types.MsgAddRateLimit{
		Authority:         validAuthority,
		Denom:             "uatom",
		ChannelOrClientId: "channel-0",
		MaxPercentSend:    sdkmath.Int{},
		MaxPercentRecv:    sdkmath.NewInt(10),
		DurationHours:     24,
	}
	require.NotPanics(t, func() {
		err := msgAdd.ValidateBasic()
		require.Error(t, err)
	})

	msgUpdate := &types.MsgUpdateRateLimit{
		Authority:         validAuthority,
		Denom:             "uatom",
		ChannelOrClientId: "channel-0",
		MaxPercentSend:    sdkmath.NewInt(10),
		MaxPercentRecv:    sdkmath.Int{},
		DurationHours:     24,
	}
	require.NotPanics(t, func() {
		err := msgUpdate.ValidateBasic()
		require.Error(t, err)
	})
}
