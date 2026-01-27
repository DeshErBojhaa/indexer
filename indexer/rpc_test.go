package indexer

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
	"github.com/stretchr/testify/require"
)

type mockEthAPI struct {
	mu       sync.Mutex
	logs     []types.Log
	logErrs  []error
	logCalls int
	headers  map[uint64]*types.Header
}

func (api *mockEthAPI) GetLogs(ctx context.Context, _ map[string]interface{}) ([]types.Log, error) {
	api.mu.Lock()
	defer api.mu.Unlock()

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	api.logCalls++
	if api.logCalls <= len(api.logErrs) && api.logErrs[api.logCalls-1] != nil {
		return nil, api.logErrs[api.logCalls-1]
	}

	logs := make([]types.Log, len(api.logs))
	copy(logs, api.logs)
	return logs, nil
}

func (api *mockEthAPI) GetBlockByNumber(ctx context.Context, num string, _ bool) (*types.Header, error) {
	api.mu.Lock()
	defer api.mu.Unlock()

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if num == "" {
		return nil, fmt.Errorf("missing block number")
	}
	if num == "latest" || num == "pending" || num == "earliest" {
		return nil, fmt.Errorf("unsupported block number: %s", num)
	}
	parsed, err := hexutil.DecodeUint64(num)
	if err != nil {
		return nil, fmt.Errorf("invalid block number: %w", err)
	}
	header := api.headers[parsed]
	if header == nil {
		return nil, fmt.Errorf("header not found: %d", parsed)
	}
	return header, nil
}

func newTestClient(t *testing.T, api *mockEthAPI) *ethclient.Client {
	t.Helper()

	server := rpc.NewServer()
	require.NoError(t, server.RegisterName("eth", api))
	rpcClient := rpc.DialInProc(server)
	t.Cleanup(rpcClient.Close)
	return ethclient.NewClient(rpcClient)
}

func TestFetchLogs_SortingAndRetry(t *testing.T) {
	t.Parallel()

	logA := testLog(5, 2)
	logB := testLog(3, 1)
	logC := testLog(3, 0)

	cases := []struct {
		name    string
		logs    []types.Log
		errs    []error
		want    []types.Log
		wantErr bool
	}{
		{
			name: "sorts_by_block_then_index",
			logs: []types.Log{logA, logB, logC},
			want: []types.Log{logC, logB, logA},
		},
		{
			name: "retries_then_succeeds",
			logs: []types.Log{logA, logB, logC},
			errs: []error{errors.New("boom"), nil},
			want: []types.Log{logC, logB, logA},
		},
		{
			name:    "fails_after_retries",
			logs:    nil,
			errs:    []error{errors.New("boom"), errors.New("boom"), errors.New("boom")},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			api := &mockEthAPI{logs: tc.logs, logErrs: tc.errs, headers: map[uint64]*types.Header{}}
			client := newTestClient(t, api)
			idx := &Indexer{address: common.HexToAddress("0x1"), topic: common.HexToHash("0x2")}
			errCh := make(chan error, 1)

			got := idx.FetchLogs(context.Background(), client, 1, 2, errCh)
			require.Equal(t, tc.want, got)

			if tc.wantErr {
				select {
				case err := <-errCh:
					require.Error(t, err)
					require.ErrorIs(t, err, ErrFatal)
				default:
					t.Fatal("expected error in channel")
				}
				return
			}

			select {
			case err := <-errCh:
				t.Fatalf("unexpected error: %v", err)
			default:
			}
		})
	}
}

func TestFetchLogs_ContextCanceled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	api := &mockEthAPI{logs: nil, headers: map[uint64]*types.Header{}}
	client := newTestClient(t, api)
	idx := &Indexer{address: common.HexToAddress("0x1"), topic: common.HexToHash("0x2")}
	errCh := make(chan error, 1)

	got := idx.FetchLogs(ctx, client, 1, 2, errCh)
	require.Nil(t, got)

	select {
	case err := <-errCh:
		require.ErrorIs(t, err, context.Canceled)
	default:
		t.Fatal("expected context cancellation error")
	}
}

func testLog(blockNumber uint64, index uint) types.Log {
	return types.Log{
		BlockNumber: blockNumber,
		Index:       index,
		Topics:      []common.Hash{},
		Data:        []byte{},
	}
}
