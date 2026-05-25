# Dilithium — 抗量子签名插件

基于 **CRYSTALS-Dilithium**（NIST FIPS 204 标准）的 chain33 抗量子加密插件。

## 算法简介

| 项目 | 说明 |
|---|---|
| 算法 | CRYSTALS-Dilithium2（NIST PQC 标准化，FIPS 204） |
| 安全级别 | NIST Level 1（等效 AES-128 抗量子强度） |
| 数学基础 | Module-LWE / Module-SIS 格密码 |
| Go 库 | `github.com/cloudflare/circl v1.6.3` |
| 量子安全性 | ✅ 抵抗 Shor 算法攻击 |

## 关键参数

| 参数 | 值 |
|---|---|
| Crypto ID | `261` |
| Address ID | `4` |
| 地址版本字节 | `8`（base58 前缀 `4...`，区别于 BTC `1...`/`3...`） |
| 私钥大小 | 2,528 bytes |
| 公钥大小 | 1,312 bytes |
| 地址格式 | `4...` 开头的 base58（34字符） |

### 性能（Intel i7-14700, Windows）

| 操作 | 耗时 |
|---|---|
| 生成密钥对 | ~48 µs |
| 签名 | ~260 µs |
| 验签 | ~37 µs |

> Dilithium 主要开销在签名/密钥体积（约 30x vs secp256k1）。

## 文件结构

```
plugin/plugin/crypto/dilithium/
├── dilithium.go              # Crypto 驱动
├── address.go                # 地址驱动
├── dilithium_test.go         # 11 tests + 3 benchmarks
└── README.md
```

## CLI 使用

所有操作均复用现有 CLI 命令，无需单独工具：

```bash
# 1. 创建量子账户（自动生成 dilithium 密钥对）
./chain33-cli.exe account create -t 4 -l quantum

# 2. 查看量子地址私钥（返回 2528-byte hex）
./chain33-cli.exe account dump_key -a 4...

# 3. 公钥→地址（复用 account p2addr）
./chain33-cli.exe account p2addr -t 4 -p <pubkey-hex>

# 4. 构造转账交易
./chain33-cli.exe coins transfer -a 100 -t 0x...

# 5. 量子签名（关键：加 -p 4）
./chain33-cli.exe wallet sign -k <2528-byte-privkey-hex> -p 4 -d <raw-tx-hex>

# 6. 广播交易
./chain33-cli.exe wallet send -d <signed-tx-hex>
```

## 架构集成

```
chain33 核心（不改动）
  crypto.Register()        ←── 驱动注册
  address.RegisterDriver() ←── 地址注册
  CheckSign()              ←── 按 sign.Ty 自动路由
  CheckAddress()           ←── 自动识别量子地址

plugin 模块
  dilithium/init() → crypto.Register("dilithium", ...)
  dilithium/init() → address.RegisterDriver(4, ...)
```

## 助记词与密钥派生

**同一助记词可派生量子密钥，无需单独助记词。**

```
BIP39 助记词 → PBKDF2 → BIP32 Master → BIP44: m/44'/coinType'/0'/0/index
                                                      ↓
                                                32-byte seed
                                                      ↓
                                          mode2.NewKeyFromSeed()
                                                      ↓
                                            Dilithium 密钥对
```
