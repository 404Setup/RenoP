---
title: Token 與 GPG 簽名
order: 2
category: 安全
description: 細粒度機器憑據、恢復材料與 OpenPGP 釋出校驗
---

# Token 與 GPG 簽名

RenoP 將瀏覽器會話、API Token、密碼認證、恢復材料與製品簽名金鑰分離，並分別使用不同的儲存、傳輸與撤銷規則。

[二次驗證](../security/two-step-verification.md)說明驗證器配置、Passkey 二次驗證、待完成登入響應與恢復流程。二次驗證
Passkey 不算作初次登入方式。離線恢復會移除驗證器並關閉 Passkey 二次驗證。郵件重置密碼會保留這兩項設定。

## API Token 與恢復材料

API Token 使用 256 位隨機數與 `rnp_pat_` 字首。金鑰只顯示一次，僅儲存 SHA-256 查詢摘要。每個 Token 具有
私有名稱、一個或多個許可權、可選精確儲存庫/包/團隊/域目標及可選有效期。賬號最多擁有 50 個 Token，每個
Token 最多包含 128 個目標。

應使用最小許可權與儘可能短的有效期。Token 策略與所屬賬號當前系統、儲存庫、域或包團隊許可權必須同時允許操作。
撤銷會立即清理認證快取。舊版明文上傳 Token 會遷移為雜湊相容憑據。

瀏覽器會話只使用 Cookie，Basic 只用於包協議，API 自動化使用 `Authorization: Bearer <token>`。查詢引數中的
憑據會被忽略或拒絕。

恢復程式碼獨立於 API Token。一次生成 12 串一次性高強度程式碼，只儲存 Argon2id verifier。4 串不同且未使用的
程式碼會原子重設密碼、消耗程式碼、撤銷會話並重新啟用密碼登入。應離線儲存，並在使用或疑似洩露後重新生成。

---

## OpenPGP 分離簽名校驗

Maven 儲存庫可要求製品公開前具有有效 `.asc` 分離簽名。使用者在賬號中註冊公鑰，私鑰不會進入 RenoP。

### 啟用校驗

```yaml
repositories:
  releases:
    name: releases
    format: maven
    require_gpg_signature: true
```

### 釋出流程

1. RenoP 將製品流式寫入 `.renop.tmp.gpg` 並建立有界待處理釋出。
2. 匹配 `.asc` 可在截止時間內先於或晚於製品上傳。
3. RenoP 解析無歧義的已註冊指紋，並在儲存庫門控內重新檢查簽名、上傳者與儲存庫/域策略。
4. 有效製品/簽名對原子提交，並儲存驗證後設資料供 UI 使用。
5. 無效、缺失、過期、已刪除或未授權釋出使用穩定原因失敗。

金鑰伺服器 URL 必須使用 HTTPS，並配置在 `server.gpg.key_servers`。出站請求遵循代理策略，使用有界客戶端，
且絕不會上傳私鑰。
