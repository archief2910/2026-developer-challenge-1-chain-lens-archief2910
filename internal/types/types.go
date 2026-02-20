package types

// Fixture is the JSON input format
type Fixture struct {
	Network  string          `json:"network"`
	RawTx    string          `json:"raw_tx"`
	Prevouts []FixturePrevout `json:"prevouts"`
}

type FixturePrevout struct {
	Txid            string `json:"txid"`
	Vout            uint32 `json:"vout"`
	ValueSats       int64  `json:"value_sats"`
	ScriptPubKeyHex string `json:"script_pubkey_hex"`
}

// Parsed raw transaction
type RawTransaction struct {
	Version    uint32
	Inputs     []TxInput
	Outputs    []TxOutput
	Witnesses  [][]WitnessItem
	Locktime   uint32
	IsSegwit   bool

	// Byte tracking for weight
	TotalBytes       int
	WitnessBytes     int
	NonWitnessBytes  int
}

type TxInput struct {
	Txid       [32]byte
	Vout       uint32
	ScriptSig  []byte
	Sequence   uint32
}

type TxOutput struct {
	Value        int64
	ScriptPubKey []byte
}

type WitnessItem = []byte

// Prevout data matched to an input
type Prevout struct {
	ValueSats       int64  `json:"value_sats"`
	ScriptPubKeyHex string `json:"script_pubkey_hex"`
}

// Relative timelock (BIP68)
type RelativeTimelock struct {
	Enabled bool   `json:"enabled"`
	Type    string `json:"type,omitempty"`
	Value   int    `json:"value,omitempty"`
}

// SegWit savings analysis
type SegwitSavings struct {
	WitnessBytes    int     `json:"witness_bytes"`
	NonWitnessBytes int     `json:"non_witness_bytes"`
	TotalBytes      int     `json:"total_bytes"`
	WeightActual    int     `json:"weight_actual"`
	WeightIfLegacy  int     `json:"weight_if_legacy"`
	SavingsPct      float64 `json:"savings_pct"`
}

// Warning
type Warning struct {
	Code string `json:"code"`
}

// VinReport is the JSON output for each input
type VinReport struct {
	Txid             string            `json:"txid"`
	Vout             uint32            `json:"vout"`
	Sequence         uint32            `json:"sequence"`
	ScriptSigHex     string            `json:"script_sig_hex"`
	ScriptAsm        string            `json:"script_asm"`
	Witness          []string          `json:"witness"`
	ScriptType       string            `json:"script_type"`
	Address          *string           `json:"address"`
	Prevout          Prevout           `json:"prevout"`
	RelativeTimelock RelativeTimelock  `json:"relative_timelock"`
	WitnessScriptAsm *string           `json:"witness_script_asm,omitempty"`
}

// VoutReport is the JSON output for each output
type VoutReport struct {
	N               int     `json:"n"`
	ValueSats       int64   `json:"value_sats"`
	ScriptPubKeyHex string  `json:"script_pubkey_hex"`
	ScriptAsm       string  `json:"script_asm"`
	ScriptType      string  `json:"script_type"`
	Address         *string `json:"address"`
	// OP_RETURN fields (only present when script_type == "op_return")
	OpReturnDataHex  *string `json:"op_return_data_hex,omitempty"`
	OpReturnDataUTF8 *string `json:"op_return_data_utf8,omitempty"`
	OpReturnProtocol *string `json:"op_return_protocol,omitempty"`
}

// AnalysisResult is the full JSON output
type AnalysisResult struct {
	OK              bool           `json:"ok"`
	Network         string         `json:"network,omitempty"`
	Segwit          bool           `json:"segwit"`
	Txid            string         `json:"txid"`
	Wtxid           *string        `json:"wtxid"`
	Version         uint32         `json:"version"`
	Locktime        uint32         `json:"locktime"`
	SizeBytes       int            `json:"size_bytes"`
	Weight          int            `json:"weight"`
	Vbytes          int            `json:"vbytes"`
	TotalInputSats  int64          `json:"total_input_sats"`
	TotalOutputSats int64          `json:"total_output_sats"`
	FeeSats         int64          `json:"fee_sats"`
	FeeRateSatVb    float64        `json:"fee_rate_sat_vb"`
	RbfSignaling    bool           `json:"rbf_signaling"`
	LocktimeType    string         `json:"locktime_type"`
	LocktimeValue   uint32         `json:"locktime_value"`
	SegwitSavings   *SegwitSavings `json:"segwit_savings"`
	Vin             []VinReport    `json:"vin"`
	Vout            []VoutReport   `json:"vout"`
	Warnings        []Warning      `json:"warnings"`
}

// ErrorResult for error output
type ErrorResult struct {
	OK    bool       `json:"ok"`
	Error ErrorInfo  `json:"error"`
}

type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
