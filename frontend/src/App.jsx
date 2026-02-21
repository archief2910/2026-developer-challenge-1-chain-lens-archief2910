import { useState, useEffect } from 'react'
import { Tooltip } from 'react-tooltip'

const TOOLTIPS = {
  input: "An input is money coming FROM a previous transaction. Think of it like a bill or coin you previously received — you're now spending it to pay someone else.",
  output: "An output is where the money GOES. It's like writing a check — it locks the Bitcoin so only the recipient can spend it later.",
  fee: "The fee is what you pay the miner to process your transaction. It's calculated as: Total Inputs - Total Outputs. Higher fees = faster confirmation.",
  feerate: "Fee rate tells you how much you're paying per unit of 'size'. Measured in satoshis per virtual byte (sat/vB). Higher rates get confirmed faster!",
  vbytes: "Virtual bytes (vB) is the 'size' of your transaction after SegWit discounts. Witness data (signatures) only count as 1/4 of regular data.",
  weight: "Weight units (WU) measure transaction size: (non-witness bytes × 4) + witness bytes. 1 vB = 4 WU. Block limit is 4,000,000 WU.",
  segwit: "SegWit (Segregated Witness) separates signature data from the transaction, giving it a 50-75% discount. It also fixes transaction malleability.",
  txid: "Transaction ID is a unique fingerprint of your transaction (64 character hash). It's what you'll look up to see if it's confirmed.",
  wtxid: "Witness Transaction ID includes the signature data in the hash. Different from txid for SegWit transactions. Used internally by nodes.",
  rbf: "Replace-By-Fee (RBF) lets you replace an unconfirmed transaction with a higher-fee version. Useful if you set the fee too low!",
  locktime: "Locktime delays when a transaction can be included in a blockchain. Can be based on block height or specific time.",
  absolute_timelock: "Absolute Timelock (Locktime) says 'this transaction cannot be mined BEFORE block #X or date Y'. It's an absolute deadline.",
  relative_timelock: "Relative Timelock says 'this input cannot be spent UNTIL X blocks/time after the spending transaction is confirmed'. Enforces sequencing.",
  opreturn: "OP_RETURN is a special output that stores data on Bitcoin (not money). It's provably unspendable — the money is 'burned' or just storing data.",
  op_return: "OP_RETURN is a special output that stores data on Bitcoin (not money). It's provably unspendable — the money is 'burned' or just storing data. Used for Ordinals, staking, and more!",
  p2wpkh: "P2WPKH (Pay-to-Witness-Public-Key-Hash) is the most common modern Bitcoin address. Starts with 'bc1q'. Cheapest to spend, best for most users.",
  p2wsh: "P2WSH (Pay-to-Witness-Script-Hash) is used for complex scripts like multisig. Starts with 'bc1q'. More flexible but slightly more expensive.",
  p2tr: "P2TR (Pay-to-Taproot) is the newest Bitcoin address type. Starts with 'bc1p'. Best privacy, lowest fees for complex setups, uses Schnorr signatures.",
  p2pkh: "P2PKH (Pay-to-Public-Key-Hash) was the original Bitcoin address type. Starts with '1'. Legacy format, being phased out.",
  p2sh: "P2SH (Pay-to-Script-Hash) wraps complex scripts in a simple address. Starts with '3'. Common for multisig and older SegWit setups.",
  dust: "Dust is tiny amounts of Bitcoin (under 546 sats) that cost more to spend than they're worth. Best avoided!",
  witness: "Witness data contains the signatures and keys that prove you own the Bitcoin. In SegWit, this gets a 75% discount!",
  tx_explain: "A Bitcoin transaction is like a digital check. You 'spend' money you received before (inputs) and create new payments (outputs). The difference is the miner fee.",
  mining_fee: "Mining fees go to the miners who process transactions and secure the network. Higher fees = faster confirmation during busy times.",
  segwit_explain: "SegWit reduces transaction size by separating signature data, giving up to 75% discount. More transactions fit in each block!",
  merkle_root: "Merkle Root is a single hash that represents all transactions in a block. It lets you verify a transaction is in a block without downloading everything.",
  coinbase: "Coinbase is the first transaction in every block — it creates new Bitcoin as miner reward!",
  bip34: "BIP34 is a rule that includes the block height in the coinbase input. This proves which block the miner solved.",
  timelock: "Timelock delays when a transaction can be included in a blockchain. Can be based on block height or specific time.",
  satoshi: "Satoshi (sat) is the smallest Bitcoin unit = 0.00000001 BTC. There are 100 million sats in one Bitcoin.",
}

function TooltipWrapper({ term, children }) {
  const tip = TOOLTIPS[term] || term
  return (
    <span data-tooltip-id="bitcoin-tooltip" data-tooltip-content={tip}>
      {children || term}
    </span>
  )
}

function formatSats(sats) {
  if (sats === undefined || sats === null) return '?'
  const btc = sats / 100000000
  if (btc >= 0.001) return btc.toFixed(8).replace(/0+$/, '').replace(/\.$/, '') + ' BTC'
  return sats.toLocaleString() + ' sats'
}

function formatNumber(n) {
  if (n === undefined || n === null) return '?'
  return n.toLocaleString()
}

function ScriptBadge({ type }) {
  const cls = {
    p2wpkh: 'badge-p2wpkh', p2wsh: 'badge-p2wsh', p2tr: 'badge-p2tr',
    p2pkh: 'badge-p2pkh', p2sh: 'badge-p2sh', op_return: 'badge-op_return',
    'p2sh-p2wpkh': 'badge-p2sh', 'p2sh-p2wsh': 'badge-p2sh',
    p2tr_keypath: 'badge-p2tr', p2tr_scriptpath: 'badge-p2tr'
  }[type] || 'badge-unknown'
  return <span className={`badge ${cls}`}>{type || 'unknown'}</span>
}

const FIXTURES = [
  'tx_legacy_p2pkh', 'tx_legacy_p2sh_p2wsh', 'tx_multi_input_legacy',
  'tx_segwit_p2wpkh_p2tr', 'multi_input_segwit', 'prevouts_unordered',
  'segwit_nested_scriptsig_empty_witness_item'
]

function App() {
  const [activeTab, setActiveTab] = useState('tx')
  const [txInput, setTxInput] = useState('')
  const [txResult, setTxResult] = useState(null)
  const [txError, setTxError] = useState(null)
  const [txLoading, setTxLoading] = useState(false)
  const [blockLoading, setBlockLoading] = useState(false)
  const [blockError, setBlockError] = useState(null)
  const [blockResult, setBlockResult] = useState(null)
  const [fileBlk, setFileBlk] = useState(null)
  const [fileRev, setFileRev] = useState(null)
  const [fileXor, setFileXor] = useState(null)
  const [techOpen, setTechOpen] = useState(false)
  const [expandedTxs, setExpandedTxs] = useState({})

  const handleTab = (tab) => {
    setActiveTab(tab)
    setTxError(null)
    setBlockError(null)
  }

  const loadExample = async (name) => {
    try {
      const resp = await fetch(`/fixtures/transactions/${name}.json`)
      if (!resp.ok) {
        setTxInput(`Could not load example. Paste fixture JSON manually.`)
        return
      }
      const text = await resp.text()
      setTxInput(text)
    } catch (e) {
      setTxInput(`Error loading example: ${e.message}`)
    }
  }

  const analyzeTx = async () => {
    if (!txInput.trim()) return

    setTxLoading(true)
    setTxError(null)
    setTxResult(null)

    try {
      const json = JSON.parse(txInput)
      const resp = await fetch('/api/analyze', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(json)
      })
      const result = await resp.json()
      if (!result.ok) {
        throw new Error(result.error?.message || 'Analysis failed')
      }
      setTxResult(result)
    } catch (e) {
      setTxError(e.message)
    } finally {
      setTxLoading(false)
    }
  }

  const analyzeBlock = async () => {
    if (!fileBlk || !fileRev || !fileXor) {
      setBlockError('Please select all three files (blk, rev, xor)')
      return
    }

    setBlockLoading(true)
    setBlockError(null)
    setBlockResult(null)

    try {
      const form = new FormData()
      form.append('blk', fileBlk)
      form.append('rev', fileRev)
      form.append('xor', fileXor)

      const resp = await fetch('/api/analyze-block', {
        method: 'POST',
        body: form
      })
      const result = await resp.json()
      if (!result.ok) {
        throw new Error(result.error?.message || 'Block analysis failed')
      }
      setBlockResult(result.blocks || [])
    } catch (e) {
      setBlockError(e.message)
    } finally {
      setBlockLoading(false)
    }
  }

  const toggleBlockTx = (key) => {
    setExpandedTxs(prev => ({ ...prev, [key]: !prev[key] }))
  }

  return (
    <>
      <header className="header">
        <span className="logo-icon">🔗</span>
        <span className="logo">Chain Lens</span>
        <span className="header-subtitle">Bitcoin Transaction Visualizer</span>
      </header>

      <div className="tabs">
        <div className={`tab ${activeTab === 'tx' ? 'active' : ''}`} onClick={() => handleTab('tx')}>
          🔍 Transaction
        </div>
        <div className={`tab ${activeTab === 'block' ? 'active' : ''}`} onClick={() => handleTab('block')}>
          📦 Block
        </div>
      </div>

      <div className="container">
        {activeTab === 'tx' && (
          <div className="tab-content active">
            <div className="input-section">
              <div className="card">
                <div className="card-title">📋 Load Transaction</div>
                <div className="input-group">
                  <label className="input-label">Paste fixture JSON (with raw_tx and prevouts)</label>
                  <textarea
                    rows={6}
                    value={txInput}
                    onChange={(e) => setTxInput(e.target.value)}
                    placeholder='{"raw_tx": "0100...", "prevouts": [...]}'
                  />
                  <div className="btn-row">
                    <button className="btn btn-primary" onClick={analyzeTx} disabled={txLoading}>
                      {txLoading ? <><span className="spinner"></span> Analyzing...</> : '🔍 Analyze Transaction'}
                    </button>
                    <button className="btn btn-secondary" onClick={() => { setTxInput(''); setTxResult(null); setTxError(null) }}>
                      Clear
                    </button>
                  </div>
                  <div className="input-label" style={{ marginTop: '0.25rem' }}>Or try an example:</div>
                  <div className="examples">
                    {FIXTURES.map(name => (
                      <button key={name} className="example-btn" onClick={() => loadExample(name)}>
                        {name.replace('tx_', '').replace(/_/g, ' ')}
                      </button>
                    ))}
                  </div>
                </div>
              </div>
            </div>

            {txError && <div className="error-box">⚠️ {txError}</div>}

            {txResult && <TxResults data={txResult} techOpen={techOpen} setTechOpen={setTechOpen} />}
          </div>
        )}

        {activeTab === 'block' && (
          <div className="tab-content active">
            <div className="input-section">
              <div className="card">
                <div className="card-title">📦 Upload Block Files</div>
                <div className="file-input-grid">
                  <div className="input-group">
                    <label className="input-label">blk*.dat</label>
                    <input type="file" accept=".dat" onChange={(e) => setFileBlk(e.target.files[0])} />
                  </div>
                  <div className="input-group">
                    <label className="input-label">rev*.dat</label>
                    <input type="file" accept=".dat" onChange={(e) => setFileRev(e.target.files[0])} />
                  </div>
                  <div className="input-group">
                    <label className="input-label">xor.dat</label>
                    <input type="file" accept=".dat" onChange={(e) => setFileXor(e.target.files[0])} />
                  </div>
                </div>
                <div className="btn-row" style={{ marginTop: '1rem' }}>
                  <button className="btn btn-primary" onClick={analyzeBlock} disabled={blockLoading}>
                    {blockLoading ? <><span className="spinner"></span> Analyzing blocks...</> : '📦 Analyze Block'}
                  </button>
                </div>
              </div>
            </div>

            {blockError && <div className="error-box">⚠️ {blockError}</div>}

            {blockResult && <BlockResults blocks={blockResult} expandedTxs={expandedTxs} toggleTx={toggleBlockTx} />}
          </div>
        )}
      </div>

      {blockLoading && (
        <div className="loading-overlay">
          <div className="loading-content">
            <div className="loading-spinner"></div>
            <div className="loading-text">Analyzing blocks... this may take a while</div>
          </div>
        </div>
      )}

      <Tooltip id="bitcoin-tooltip" style={{ backgroundColor: '#1a2233', border: '1px solid #6366f1', borderRadius: '8px', padding: '12px', fontSize: '13px', maxWidth: '280px' }} />
    </>
  )
}

function TxResults({ data, techOpen, setTechOpen }) {
  const d = data
  const totalIn = d.vin?.reduce((s, v) => s + (v.prevout?.value_sats || 0), 0) || 0
  const totalOut = d.vout?.reduce((s, v) => s + (v.value_sats || 0), 0) || 0
  const fee = d.fee_sats || 0
  const feeRate = d.fee_rate_sat_vb || 0
  const numIn = d.vin?.length || 0
  const numOut = d.vout?.length || 0
  const warnings = d.warnings || []
  const isSegwit = d.segwit || false
  const segwitSavings = d.segwit_savings

  return (
    <div className="results">
      <div className="intro-banner">
        <div className="intro-icon">💡</div>
        <div className="intro-text">
          <strong>What is a Bitcoin Transaction?</strong> A transaction is like a digital payment that moves Bitcoin from one person to another. 
          The <TooltipWrapper term="input">sender uses money they previously received</TooltipWrapper>, and creates <TooltipWrapper term="output">new payments to recipients</TooltipWrapper>. 
          The difference between what goes in and what comes out is the <TooltipWrapper term="fee">miner's fee</TooltipWrapper>!
        </div>
      </div>

      <div className="story-grid">
        <div className="story-card what">
          <div className="story-icon">📝</div>
          <div className="story-title">What happened?</div>
          <div className="story-value">{numIn} → {numOut}</div>
          <div className="story-desc">
            <TooltipWrapper term="input">{numIn} input{numIn !== 1 ? 's' : ''}</TooltipWrapper> were spent to create{' '}
            <TooltipWrapper term="output">{numOut} output{numOut !== 1 ? 's' : ''}</TooltipWrapper>.
            {isSegwit ? ' ⚡ Uses SegWit for reduced fees.' : ' 📜 Legacy transaction (no SegWit discount).'}
          </div>
        </div>

        <div className="story-card who">
          <div className="story-icon">👥</div>
          <div className="story-title">Who paid whom?</div>
          <div className="story-value">{formatSats(totalIn)}</div>
          <div className="story-desc">
            Total value moved. {numOut > 1 ? `Split across ${numOut} recipients.` : 'Sent to 1 recipient.'}
          </div>
        </div>

        <div className="story-card cost">
          <div className="story-icon">💰</div>
          <div className="story-title">What did it cost?</div>
          <div className="story-value">{formatSats(fee)}</div>
          <div className="story-desc">
            <TooltipWrapper term="fee">Fee</TooltipWrapper> of {formatNumber(fee)} sats at {feeRate.toFixed(2)} <TooltipWrapper term="feerate">sat/vB</TooltipWrapper>.{' '}
            <TooltipWrapper term="vbytes">{d.vbytes} vB</TooltipWrapper> size, <TooltipWrapper term="weight">{d.weight} WU</TooltipWrapper> weight.
          </div>
        </div>

        <div className="story-card risk">
          <div className="story-icon">{warnings.length > 0 ? '⚠️' : '✅'}</div>
          <div className="story-title">Any risks?</div>
          <div className="story-value">{warnings.length > 0 ? warnings.length + ' warning' + (warnings.length > 1 ? 's' : '') : 'None'}</div>
          <div className="story-desc">
            {warnings.length > 0 ? warnings.map(w => w.code).join(', ') : 'No issues detected in this transaction.'}
          </div>
        </div>
      </div>

      <div className="flow-container">
        <div className="flow-header">⛓️ Value Flow</div>
        <div className="flow-layout">
            <div className="flow-column">
            <div className="flow-col-label"><TooltipWrapper term="input">Inputs</TooltipWrapper> (spent)</div>
            {(d.vin || []).map((inp, i) => (
              <div key={i} className="flow-item input">
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <div className="flow-item-value">{formatSats(inp.prevout?.value_sats)}</div>
                  <TooltipWrapper term={inp.script_type}><ScriptBadge type={inp.script_type} /></TooltipWrapper>
                </div>
                <div className="flow-item-addr">{inp.address || inp.prevout?.address || 'Unknown'}</div>
                <div className="flow-item-label">#{i} · {inp.txid ? inp.txid.slice(0, 12) + '...:' + inp.vout : ''}</div>
              </div>
            ))}
          </div>
          <div className="flow-arrow">→</div>
          <div className="flow-column">
            <div className="flow-col-label"><TooltipWrapper term="output">Outputs</TooltipWrapper> (created)</div>
            {(d.vout || []).map((out, i) => (
              <div key={i} className="flow-item output">
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <div className="flow-item-value">{formatSats(out.value_sats)}</div>
                  <TooltipWrapper term={out.script_type}><ScriptBadge type={out.script_type} /></TooltipWrapper>
                </div>
                <div className="flow-item-addr">{out.address || (out.script_type === 'op_return' ? 'OP_RETURN (data)' : 'Unknown')}</div>
                <div className="flow-item-label">Output #{i}</div>
              </div>
            ))}
            <div className="flow-item fee">
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <div className="flow-item-value">{formatSats(fee)}</div>
                <TooltipWrapper term="fee"><span className="badge" style={{ background: 'var(--orange-dim)', color: 'var(--orange)' }}>MINER FEE</span></TooltipWrapper>
              </div>
              <div className="flow-item-label">Fee goes to the miner who includes this tx in a block</div>
            </div>
          </div>
        </div>
      </div>

      <div className="stats-grid">
        <div className="stat-item">
          <div className="stat-label"><TooltipWrapper term="txid">TXID</TooltipWrapper></div>
          <div className="stat-value mono" style={{ fontSize: '0.72rem', wordBreak: 'break-all' }}>{d.txid || '?'}</div>
        </div>
        <div className="stat-item">
          <div className="stat-label">Version</div>
          <div className="stat-value">{d.version || '?'}</div>
        </div>
        <div className="stat-item">
          <div className="stat-label">Size</div>
          <div className="stat-value">{formatNumber(d.size_bytes)} bytes</div>
        </div>
        <div className="stat-item">
          <div className="stat-label"><TooltipWrapper term="vbytes">Virtual Size</TooltipWrapper></div>
          <div className="stat-value">{formatNumber(d.vbytes)} vB</div>
        </div>
        <div className="stat-item">
          <div className="stat-label"><TooltipWrapper term="weight">Weight</TooltipWrapper></div>
          <div className="stat-value">{formatNumber(d.weight)} WU</div>
        </div>
        <div className="stat-item">
          <div className="stat-label"><TooltipWrapper term="locktime">Locktime</TooltipWrapper></div>
          <div className="stat-value">{d.locktime_type || 'none'} {d.locktime_value ? `(${d.locktime_value})` : ''}</div>
        </div>
        <div className="stat-item">
          <div className="stat-label"><TooltipWrapper term="rbf">RBF Signaling</TooltipWrapper></div>
          <div className="stat-value">{d.rbf_signaling ? '✅ Yes' : '❌ No'}</div>
        </div>
        <div className="stat-item">
          <div className="stat-label"><TooltipWrapper term="segwit">SegWit</TooltipWrapper></div>
          <div className="stat-value">{isSegwit ? '✅ Yes' : '❌ No'}</div>
        </div>
      </div>

      {warnings.length > 0 && (
        <div className="card" style={{ marginBottom: '1.5rem' }}>
          <div className="card-title">⚠️ Warnings</div>
          <div className="warnings">
            {warnings.map((w, i) => {
              const icons = { HIGH_FEE: '🔥', DUST_OUTPUT: '🧹', UNKNOWN_OUTPUT_SCRIPT: '❓', RBF_SIGNALING: '🔄' }
              const descs = {
                HIGH_FEE: "This transaction pays an unusually high fee. Double-check before broadcasting.",
                DUST_OUTPUT: "Contains a tiny output that may cost more to spend than it's worth.",
                UNKNOWN_OUTPUT_SCRIPT: "One or more outputs use an unrecognized script type.",
                RBF_SIGNALING: "This transaction signals it can be replaced with a higher-fee version before confirmation."
              }
              return (
                <div key={i} className={`warning-item ${w.code}`}>
                  <span className="warning-icon">{icons[w.code] || '⚠️'}</span>
                  <div>
                    <span className="warning-code">{w.code}</span>{' '}
                    <span className="warning-text">— {w.message || descs[w.code] || ''}</span>
                  </div>
                </div>
              )
            })}
          </div>
        </div>
      )}

      {segwitSavings && (
        <div className="card segwit-container" style={{ marginBottom: '1.5rem' }}>
          <div className="card-title">⚡ <TooltipWrapper term="segwit">SegWit Savings</TooltipWrapper></div>
          <div style={{ display: 'flex', alignItems: 'center', gap: '1.5rem', marginBottom: '1rem' }}>
            <div><span className="savings-pct">{segwitSavings.savings_pct}%</span> <span style={{ color: 'var(--text-muted)' }}>weight saved</span></div>
            <div style={{ fontSize: '0.8rem', color: 'var(--text-secondary)' }}>
              Witness: {formatNumber(segwitSavings.witness_bytes)} bytes · Non-witness: {formatNumber(segwitSavings.non_witness_bytes)} bytes
            </div>
          </div>
          <div className="segwit-bars">
            <div className="segwit-bar-row">
              <span className="segwit-bar-label">Actual weight</span>
              <div className="segwit-bar-track">
                <div className="segwit-bar-fill actual" style={{ width: `${(segwitSavings.weight_actual / Math.max(segwitSavings.weight_actual, segwitSavings.weight_if_legacy)) * 100}%` }}>
                  {formatNumber(segwitSavings.weight_actual)} WU
                </div>
              </div>
            </div>
            <div className="segwit-bar-row">
              <span className="segwit-bar-label">If legacy</span>
              <div className="segwit-bar-track">
                <div className="segwit-bar-fill legacy" style={{ width: `${(segwitSavings.weight_if_legacy / Math.max(segwitSavings.weight_actual, segwitSavings.weight_if_legacy)) * 100}%` }}>
                  {formatNumber(segwitSavings.weight_if_legacy)} WU
                </div>
              </div>
            </div>
          </div>
        </div>
      )}

      <div className="card">
        <div className="tech-toggle" onClick={() => setTechOpen(!techOpen)}>
          {techOpen ? '▼' : '▶'} Show technical details (hex, scripts, witness data)
        </div>
        <div className={`tech-content ${techOpen ? 'open' : ''}`}>
          {(d.vin || []).map((inp, i) => (
            <div key={i} className="tech-detail">
              <div className="tech-label">Input #{i}</div>
              <pre>{`TXID: ${inp.txid || '?'}
VOUT: ${inp.vout ?? '?'}
Sequence: 0x${(inp.sequence || 0).toString(16).toUpperCase().padStart(8, '0')}
Input Script Type: ${inp.script_type || '?'}
ScriptSig ASM: ${inp.script_asm || '(empty)'}${inp.witness ? '\nWitness: ' + JSON.stringify(inp.witness) : ''}${inp.relative_timelock ? '\nRelative Timelock: ' + JSON.stringify(inp.relative_timelock) : ''}`}</pre>
            </div>
          ))}
          {(d.vout || []).map((out, i) => (
            <div key={i} className="tech-detail">
              <div className="tech-label">Output #{i} — {out.script_type || 'unknown'}</div>
              <pre>{`Value: ${out.value_sats} sats
Address: ${out.address || 'N/A'}
Script Type: ${out.script_type || '?'}
Script ASM: ${out.script_asm || '?'}
ScriptPubKey: ${out.script_pubkey_hex || '?'}${out.op_return_data_hex ? '\nOP_RETURN Data (hex): ' + out.op_return_data_hex + '\nOP_RETURN Data (UTF-8): ' + (out.op_return_data_utf8 || '(binary)') + '\nProtocol: ' + (out.op_return_protocol || 'unknown') : ''}`}</pre>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}

function BlockResults({ blocks, expandedTxs, toggleTx }) {
  if (!blocks || blocks.length === 0) {
    return <div className="error-box">No blocks parsed.</div>
  }

  let totalBlocks = 0
  let totalTxs = 0

  try {
    totalBlocks = blocks.length
    totalTxs = blocks.reduce((sum, b) => {
      try {
        const blk = typeof b === 'string' ? JSON.parse(b) : b
        return sum + (blk.tx_count || 0)
      } catch (e) {
        return sum
      }
    }, 0)
  } catch (e) {
    return <div className="error-box">Error parsing block data: {e.message}</div>
  }

  return (
    <div className="results">
      <div className="intro-banner">
        <div className="intro-icon">⛓️</div>
        <div className="intro-text">
          <strong>What is a Bitcoin Block?</strong> A block is like a page in a ledger — it contains a batch of transactions that have been confirmed together. 
          Blocks are chained together to form the blockchain. Each block includes a group of transactions, the <TooltipWrapper term="merkle_root">Merkle Root</TooltipWrapper> for verification, 
          and is secured by <TooltipWrapper term="coinbase">miner rewards</TooltipWrapper>!
        </div>
      </div>

      <div className="story-grid">
        <div className="story-card what">
          <div className="story-icon">📦</div>
          <div className="story-title">Blocks Found</div>
          <div className="story-value">{totalBlocks}</div>
          <div className="story-desc">Number of blocks analyzed from the uploaded files</div>
        </div>

        <div className="story-card who">
          <div className="story-icon">📝</div>
          <div className="story-title">Total Transactions</div>
          <div className="story-value">{formatNumber(totalTxs)}</div>
          <div className="story-desc">All transactions contained in these blocks</div>
        </div>

        <div className="story-card cost">
          <div className="story-icon">💰</div>
          <div className="story-title">Avg Transactions/Block</div>
          <div className="story-value">{totalBlocks > 0 ? formatNumber(Math.round(totalTxs / totalBlocks)) : 0}</div>
          <div className="story-desc">Average transactions per block</div>
        </div>

        <div className="story-card risk">
          <div className="story-icon">⛏️</div>
          <div className="story-title">Mining Rewards</div>
          <div className="story-value">Block Subsidy</div>
          <div className="story-desc">New Bitcoin created per block (currently 3.125 BTC)</div>
        </div>
      </div>

      {blocks.map((rawBlock, bi) => {
        let b, bh, stats, txs
        try {
          b = typeof rawBlock === 'string' ? JSON.parse(rawBlock) : rawBlock
          bh = b.block_header || {}
          stats = b.block_stats || {}
          txs = b.transactions || []
        } catch (e) {
          return <div key={bi} className="error-box">Error parsing block {bi}: {e.message}</div>
        }
        
        const showCount = Math.min(txs.length, 20)
        const blockFees = txs.reduce((sum, tx) => sum + (tx.fee_sats || 0), 0)
        
        return (
          <div key={bi} className="card" style={{ marginBottom: '1.5rem' }}>
            <div className="card-title">📦 Block #{b.coinbase?.bip34_height || bi}</div>
            <div className="story-desc" style={{ marginBottom: '1rem', padding: '0.75rem', background: 'var(--bg-secondary)', borderRadius: '8px' }}>
              🔗 <strong>Block Hash:</strong> {bh.block_hash ? bh.block_hash.slice(0, 24) + '...' : '?'} — This is the unique fingerprint of this block!
            </div>
            
            <div className="stats-grid">
              <div className="stat-item">
                <div className="stat-label"><TooltipWrapper term="bip34">Block Height</TooltipWrapper></div>
                <div className="stat-value">{formatNumber(b.coinbase?.bip34_height)}</div>
              </div>
              <div className="stat-item">
                <div className="stat-label">📝 Transactions</div>
                <div className="stat-value">{formatNumber(b.tx_count)}</div>
              </div>
              <div className="stat-item">
                <div className="stat-label">💰 <TooltipWrapper term="mining_fee">Total Fees</TooltipWrapper></div>
                <div className="stat-value">{formatSats(blockFees > 0 ? blockFees : 0)}</div>
              </div>
              <div className="stat-item">
                <div className="stat-label">📊 <TooltipWrapper term="feerate">Avg Fee Rate</TooltipWrapper></div>
                <div className="stat-value">{stats.avg_fee_rate_sat_vb > 0 ? stats.avg_fee_rate_sat_vb.toFixed(2) : '0.00'} sat/vB</div>
              </div>
              <div className="stat-item">
                <div className="stat-label">⚖️ <TooltipWrapper term="weight">Total Weight</TooltipWrapper></div>
                <div className="stat-value">{formatNumber(bh.weight || stats.total_weight || 0)} WU</div>
              </div>
              <div className="stat-item">
                <div className="stat-label">✅ <TooltipWrapper term="merkle_root">Merkle Valid</TooltipWrapper></div>
                <div className="stat-value">{bh.merkle_root_valid ? '✅ Yes' : '❌ No'}</div>
              </div>
              <div className="stat-item">
                <div className="stat-label">🕐 <TooltipWrapper term="timelock">Timestamp</TooltipWrapper></div>
                <div className="stat-value" style={{ fontSize: '0.8rem' }}>{bh.timestamp ? new Date(bh.timestamp * 1000).toLocaleString() : '?'}</div>
              </div>
              <div className="stat-item">
                <div className="stat-label">⛏️ <TooltipWrapper term="coinbase">First Tx</TooltipWrapper></div>
                <div className="stat-value">{txs.length > 0 ? '✅ Coinbase' : '❌ None'}</div>
              </div>
            </div>

            {stats.script_type_summary && (
              <div style={{ marginBottom: '1rem' }}>
                <div className="tech-label">📋 Address Types in this Block</div>
                <div style={{ display: 'flex', gap: '0.5rem', flexWrap: 'wrap', marginTop: '0.5rem' }}>
                  {Object.entries(stats.script_type_summary).map(([type, count]) => (
                    <TooltipWrapper key={type} term={type}>
                      <div style={{ display: 'flex', alignItems: 'center', gap: '0.4rem', background: 'var(--bg-secondary)', padding: '0.4rem 0.75rem', borderRadius: '6px', cursor: 'help' }}>
                        <ScriptBadge type={type} />
                        <span style={{ fontSize: '0.8rem', color: 'var(--text-secondary)' }}>{count} tx{count !== 1 ? 's' : ''}</span>
                      </div>
                    </TooltipWrapper>
                  ))}
                </div>
              </div>
            )}

            <div className="tech-label" style={{ marginTop: '1rem' }}>📝 <TooltipWrapper term="tx_explain">Transactions</TooltipWrapper> in this Block</div>
            <div className="block-list">
              {txs.slice(0, showCount).map((tx, i) => {
                const isCoinbase = i === 0
                return (
                <div key={i}>
                  <div className="block-tx-item" onClick={() => toggleTx(`block-${bi}-tx-${i}`)}>
                    <span className="txid-short">
                      {isCoinbase ? '⛏️ ' : ''}{(tx.txid || '?').slice(0, 16)}...
                      {isCoinbase && <span style={{ marginLeft: '8px', fontSize: '0.7rem', color: 'var(--green)' }}>(Miner Reward)</span>}
                    </span>
                    <span className="tx-fee">
                      {isCoinbase ? formatSats(tx.total_output_sats || 0) + ' (output)' : formatSats(tx.fee_sats || 0)}
                    </span>
                  </div>
                  <div className={`block-tx-expand ${expandedTxs[`block-${bi}-tx-${i}`] ? 'open' : ''}`}>
                    <div style={{ padding: '0.75rem', fontSize: '0.8rem', color: 'var(--text-muted)', borderBottom: '1px solid var(--glass-border)' }}>
                      {isCoinbase ? '⛏️ Coinbase Transaction — This creates new Bitcoin as miner reward!' : 
                        `💰 Fee: ${formatSats(tx.fee_sats || 0)} • ${tx.vin?.length || 0} input${tx.vin?.length !== 1 ? 's' : ''} → ${tx.vout?.length || 0} output${tx.vout?.length !== 1 ? 's' : ''}`}
                    </div>
                    <pre style={{ fontSize: '0.7rem', color: 'var(--text-secondary)', overflowX: 'auto', padding: '0.75rem' }}>
                      {JSON.stringify(tx, null, 2).slice(0, 2500)}{JSON.stringify(tx, null, 2).length > 2500 ? '\n... (truncated)' : ''}
                    </pre>
                  </div>
                </div>
              )})}
              {txs.length > showCount && (
                <div style={{ textAlign: 'center', padding: '0.75rem', color: 'var(--text-muted)', fontSize: '0.85rem' }}>
                  + {txs.length - showCount} more transactions
                </div>
              )}
            </div>
          </div>
        )
      })}
    </div>
  )
}

export default App
