package sendtx

import (
	"bytes"
	"context"

	"github.com/Ethernal-Tech/solana-infrastructure/wallet"
	bin "github.com/gagliardetto/binary"
	"github.com/gagliardetto/solana-go"
)

var Ed25519ProgramID = solana.MustPublicKeyFromBase58("Ed25519SigVerify111111111111111111111111111")

const MaxBridgeTransactionReceivers = 5

// BridgeTransactionMaxReceiversComputeUnitLimit is the compute unit budget for
// bridge transactions at MaxBridgeTransactionReceivers (Solana default is 200k we 2x that).
const BridgeTransactionMaxReceiversComputeUnitLimit uint32 = 400_000

// DefaultComputeUnitLimitPerInstruction and MaxComputeUnitLimit are the
// runtime's implicit compute budget: an instruction is granted the former and a
// transaction is capped at the latter. v1 transactions have to request the
// limit explicitly, because an unset limit there means 0 compute units.
const (
	DefaultComputeUnitLimitPerInstruction uint32 = 200_000
	MaxComputeUnitLimit                   uint32 = 1_400_000
)

// MaxLoadedAccountsDataSizeBytes is the loaded accounts data size a transaction
// that requests none is granted implicitly, and also the largest value that can
// be requested. It carries over to v1 for the same reason the compute unit
// limit does: an unset limit in a v1 config means 0 bytes, which every
// transaction exceeds as soon as it loads its first account
// (MaxLoadedAccountsDataSizeExceeded).
const MaxLoadedAccountsDataSizeBytes uint32 = 64 * 1024 * 1024

type ChainConfig struct {
	MinAmountToBridge     uint64
	MinFeeForBridging     uint64
	MinOperationFeeAmount uint64
	TreasuryAddress       solana.PublicKey
	CurrencyTokenID       uint16
}

type SolanaPayload struct {
	Blockhash [32]byte          `json:"blockhash"`
	Receivers []PayloadReceiver `json:"receivers"`
	FeeAmount uint64            `json:"fee_amount"`
	BatchID   uint64            `json:"batch_id"`
	// ExpirySlot is the last slot in which the program executes the batch. The signatures cover
	// the payload, not the transaction, so anyone can resubmit a batch: without the expiry a
	// batch the oracles declared failed could still be paid next to the batch that replaces it.
	ExpirySlot uint64 `json:"expiry_slot"`
}

func (payload SolanaPayload) Marshal() ([]byte, error) {
	var buf bytes.Buffer

	enc := bin.NewBinEncoder(&buf)

	if err := enc.Encode(payload); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func (payload *SolanaPayload) Unmarshal(raw []byte) error {
	dec := bin.NewBinDecoder(raw)

	return dec.Decode(payload)
}

type PayloadReceiver struct {
	Address     [32]byte           `json:"address"`
	TokenAmount wallet.TokenAmount `json:"token_amount"`
}

type BridgingTxReceiver struct {
	Address     string             `json:"address"`
	TokenAmount wallet.TokenAmount `json:"token_amount"`
}

type BridgeRequestDto struct {
	Ctx          context.Context
	ProgramID    solana.PublicKey
	DstChainID   string
	SenderAddr   string
	Receivers    []BridgingTxReceiver
	BridgingFee  uint64
	OperationFee uint64
}

type TransferItem struct {
	Recipient solana.PublicKey
	MintIndex uint8
	Amount    uint64
}

type BridgeTransactionDto struct {
	Ctx            context.Context
	ProgramID      solana.PublicKey
	SenderAddr     string
	Receivers      []PayloadReceiver
	PayloadBytes   []byte
	SignaturePairs map[solana.PublicKey]solana.Signature
}

type BridgeVSUDto struct {
	ProgramID              solana.PublicKey
	SenderAddr             string
	AddingValidatorAddrs   []string
	RemovingValidatorAddrs []string
	BatchID                uint64
}

type HotWalletIncrementDto struct {
	ProgramID  solana.PublicKey
	SenderAddr string
	TokenMint  string
	TokenID    uint16
	Amount     uint64
}

type InitializeDto struct {
	ProgramID     solana.PublicKey
	AuthorityAddr string
	Validators    []string
	LastID        uint64
}

type RegisterTokenLockUnlockDto struct {
	ProgramID         solana.PublicKey
	AuthorityAddr     string
	TokenMint         string
	TokenID           uint16
	MinBridgingAmount uint64
}

type RegisterTokenMintBurnDto struct {
	ProgramID         solana.PublicKey
	AuthorityAddr     string
	TokenMint         string
	TokenID           uint16
	MinBridgingAmount uint64
	Decimals          uint8
	Name              string
	Symbol            string
	URI               string
}

type UpdateFeeConfigDto struct {
	ProgramID       solana.PublicKey
	AuthorityAddr   string
	MinOperationFee uint64
	BridgingFee     uint64

	UpdateTreasury     bool
	NewTreasuryAddress string
}

type UpdateProgramVersionDto struct {
	ProgramID     solana.PublicKey
	AuthorityAddr string
	VersionString string
}

// SetAuthorityDto rotates the bridge admin (FeeConfig.authority and
// ProgramConfig.authority) in one instruction.
type SetAuthorityDto struct {
	ProgramID solana.PublicKey
	// AuthorityAddr is the current authority, a signer.
	AuthorityAddr string
	// NewAuthorityAddr is the incoming authority; it co-signs the transaction,
	// so it must be an on-curve key, not a PDA.
	NewAuthorityAddr string
}

type SOLTransferDto struct {
	SenderPublicKey   string
	ReceiverPublicKey string
	Amount            uint64
}

type SPLTransferDto struct {
	SenderPublicKey   string
	ReceiverPublicKey string
	Amount            uint64
	MintTokenAddress  string
	TokenDecimals     uint8
}

type CreateInstructionDto struct {
	SenderPublicKey   string
	MintTokenAddress  string
	ReceiverPublicKey string
}

type UpdateMinBridgingAmountDto struct {
	ProgramID         solana.PublicKey
	AuthorityAddr     string
	TokenID           uint16
	MinBridgingAmount uint64
}
