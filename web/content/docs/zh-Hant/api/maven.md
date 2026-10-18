---
title: Maven 倉庫 API
order: 4
category: API 參考
description: 已驗證釋出域、域團隊、製品目錄與 Maven 客戶端訪問
---

# Maven 倉庫 API

RenoP Maven 倉庫使用已驗證的反向域名名稱空間。釋出者只需在賬號選單中建立並驗證一次域，即可在所有有權
操作的 Maven 倉庫中使用。標準 Maven 2 路徑、後設資料、分離簽名與校驗檔案保持 Maven 和 Gradle 相容。

上傳 `.jar`、`.war`、`.ear`、`.aar` 和 `.zip` 時檢查完整 ZIP 內容，包括每個成員的校驗和及歸檔結束邊界。
TAR 上傳會完整讀取未壓縮、gzip、bzip2 或 XZ 串流，檢查 TAR 結束標記與壓縮完整性。
儲存檔案和歸檔解碼後的總量均不超過 512 MiB，歸檔最多包含 `100000` 個成員。
ZIP 索引在配置記憶體前依 64 MiB 上限預檢，支援 ZIP64 與含前置資料的歸檔。Java JAR 中合法的壓縮空目錄仍可上傳，並檢查其壓縮內容。
POM/XML、JSON 和 Gradle module 中繼資料必須在 16 MiB 內完整解析；XML 最多巢狀 256 層、包含 `1000000` 個詞法項，不解析外部實體。
損壞內容在發佈配額、簽名排隊和審核之前被拒絕。檢查不會改寫被簽名的原始位元組，簽名及校驗和伴隨檔案仍由各自流程處理。

## 域驗證

通過 `POST /api/maven/domains` 建立域。RenoP 返回高強度隨機驗證碼和固定驗證目標：

- DNS 名稱空間在註冊根域建立 TXT，系統讀取全部 TXT 值並僅接受精確匹配。
- `io.github.<account>` 使用公開 GitHub 使用者的 Bio 或公開組織的 Description。
- `io.gitlab.<account>` 使用公開 GitLab 使用者的 Bio 或公開群組的 Description。

通過 `POST /api/maven/domains/:domain/verify` 發起外部驗證。每個域每 5 秒最多驗證一次。系統管理員可使用
`/verify/force` 強制通過，此操作會寫入行為日誌。

驗證後的域及其團隊在整個 RenoP 例項中共享。切換 Maven 倉庫時無需重複建立、驗證或邀請成員。

近期的 GitLab.com
繫結也可自動驗證新名稱空間：賬號必須擁有個人名稱空間或頂層群組，且證明在最近一小時內取得。公開群組成員資格、子群組所有權和自託管例項均不足以證明。詳見[第三方登入](../security/oauth-login.md)。

## 域許可權

Maven 團隊歸屬於全域性域，而非某個倉庫或單個製品：

- L0：讀取公開內容。
- L1：釋出製品。
- L2：管理版本與描述。
- L3：邀請和管理成員。
- L4：擁有並轉移域。

單次邀請請求可包含 1 至 20 個使用者名稱。非管理員新增成員時使用訊息中心邀請。所有權轉移始終保留唯一 L4
所有者，所有者必須先轉移所有權才能退出。

## 製品目錄

`GET /api/maven/repositories/:repo/domains` 列出在指定倉庫中已有製品的域。
`GET /api/maven/repositories/:repo/packages` 提供分頁搜尋。
`GET /api/maven/repositories/:repo/package?group=...&artifact=...` 返回製品及版本。L2 成員可通過對應 JSON
介面更新描述或刪除完整版本。

製品詳情響應彙總已索引的主檔案、大小、修改時間以及校驗和與 GPG 簽名覆蓋情況。
系統自動解析 POM 後設資料，提取專案名、許可證、開發者與直接依賴資訊供詳情頁展示。

L2–L4 域成員或管理員可通過製品更新介面維護獨立的 Markdown 說明文件（上限 512 KiB）。
POM 或目錄中的簡要描述仍保持為獨立欄位。

舊版 Maven 倉庫會在升級時建立目錄索引。遷移得到的域視為已驗證，但不會自動新增成員。管理員必須顯式
分配許可權。已配置的 Maven 映象繼續解析缺失製品。

## 佈局與純檔案倉庫

現代 UI 預設使用域目錄。管理員可切換到經典檔案樹，並可隨時切回。此設定只改變顯示方式：任意路徑仍會被
拒絕，釋出仍要求已驗證域和有效 Maven 路徑。

獨立的 `files` 格式用於非結構化內容，支援覆蓋、刪除、S3 與映象，但不生成校驗檔案或 POM，也不執行
OpenPGP 校驗。

## Maven 與 Gradle 客戶端訪問

讀取與發布使用 `/{repo}/{maven-path}`。Maven 或 Gradle 應使用帶有 `repository:read`、`repository:publish` 的
API Token；Basic 不接受帳號密碼。倉庫可見性控制讀取，已驗證網域成員資格及所屬帳號的 L0–L4 網域權限控制修改。
完整介面與結構描述清單見 `web/assets/openapi.yaml`。

## 資源鎖定

倉庫管理員和所屬倉庫的版主通過有效的瀏覽器會話 Cookie 管理包或版本鎖定：

- `PUT /api/maven/repositories/{repo_name}/package/locks?group={group}&artifact={artifact}`
- `DELETE /api/maven/repositories/{repo_name}/package/locks?group={group}&artifact={artifact}`

```json
{"version":"1.2.3","mode":"read","reason":"trojan"}
```

省略 `version` 或使用空字串表示鎖定整個包。DELETE 接受 `{"version":"1.2.3"}`，僅移除對應的手動鎖定，系統鎖定獨立保留。API
Token 不能管理鎖定。介面會本地化顯示公開原因：`hold`、`prohibited`、`expired`、`trojan`、`abuse`、`dmca`、`reup`、`squatting`、
`quality`。

兩種模式都會凍結寫入。`write` 保留已儲存檔案的下載。`read` 還會將後設資料限制為管理員、所屬倉庫版主、釋出域所有者與協作者（包括
L0），以及包或釋出域所繫結超級團隊的成員可見。任何人都不能下載檔案內容、POM、簽名或校驗檔案。有許可權的人員仍可檢視目錄詳情和解析後的
`maven-metadata.xml`。其他人不能通過目錄、搜尋、檔案樹、版本 API 或統計發現受限的包或版本。共享 XML 後設資料會移除隱藏版本並調整
latest/release，儲存中的原檔案不變。

鎖定覆蓋任意附屬檔案及帶時間戳的 SNAPSHOT 檔案。凍結檔案不會因快取到期而刪除，也不會從映象重新填充。版本被鎖定時，共享後設資料不能被覆蓋。整個包的永久棄用及倉庫重配置、刪除也會被阻止。詳情返回公開的
`locks`、`moderator`、`member`、`version_locked` 狀態。受限寫入返回 `423` 和 `X-Renop-Error-Code: resource_locked`。受限讀取返回
`404`。

版本刪除會在修改儲存前校驗每個座標段，拒絕路徑分隔符和點目錄別名。

全域性團隊鎖定由其繫結的包和釋出域繼承，釋出域響應包含公開的 `locks`
。釋出域鎖定會凍結驗證、成員變更、所有權轉移、關閉和新發布，覆蓋未入索引的檔案與後設資料。讀取鎖定保留已有協作者和有權版主的後設資料訪問，禁止所有檔案內容讀取。獨立驗證的子釋出域保持自身許可權。團隊成員關係與釋出域許可權會保留，並在全部適用限制解除後恢復。

系統管理員和全域性版主可使用有效的瀏覽器會話，管理釋出域在所有倉庫中的鎖定：

- `PUT /api/maven/domains/{domain}/locks`
- `DELETE /api/maven/domains/{domain}/locks`

```json
{"mode":"write","reason":"hold"}
```

PUT 使用下方請求體。DELETE 使用 `{}`，成功均返回 `204`。API 令牌和僅有倉庫許可權的版主不能管理全域性釋出域。解除人工域鎖後，系統鎖和繼承的團隊鎖仍然生效。釋出域詳情通過
`moderator` 表示當前請求的管理許可權。公開頁、賬號頁和倉庫內的釋出域頁面共用同一控制元件。倉庫更新、遷移和刪除也會檢查僅存在於磁碟或檔案索引中的鎖定名稱空間。

## 釋出域狀態與贖回

RenoP 使用 [IANA 引導資料](https://data.iana.org/rdap/dns.json)通過 RDAP 檢查註冊域。
每分鐘最多檢查 16 個到期任務。正常結果間隔六小時檢查，查詢不可用時在 15 分鐘後重試。

| 註冊狀態                                                                              | 公開鎖定原因 |
|---------------------------------------------------------------------------------------|--------------|
| `serverHold`、`clientHold`                                                            | `hold`       |
| `pendingDelete`、`restorable`、`redemptionPeriod`、`pendingRestore`，或已超過到期時間 | `expired`    |
| `clientRenewProhibited`、`serverRenewProhibited`、`renew prohibited`                  | `prohibited` |

同時識別 RDAP 中以空格分隔的等價狀態。查詢故障不會解除限制，也不會延長已知到期時間。
註冊局查詢不可用時無法完成新的狀態檢查。所有權驗證及管理員批准認領均要求狀態正常。

對於 `io.github.<account>` 和 `io.gitlab.<account>`，RenoP 檢查對應公開賬號，不查詢註冊域到期時間。
驗證時儲存不可變數字 ID 和個人或組織／群組型別。賬號不存在時凍結髮布。
即使名稱相同，ID 或型別變化也按爭議處理。未儲存 ID 的舊版已驗證賬號名稱空間需要重新提供證明才能恢復許可權。

狀態鎖凍結髮布域及其內容，保留下載和成員記錄。首次鎖定會更換驗證碼。
外部賬號或域名恢復後，當前 L4 所有者鬚髮布新的證明並點選 **申請贖回**，
使用有效的 `renop_session` Cookie 呼叫 `POST /api/maven/domains/{domain}/redeem`。
每個域每五秒最多嘗試一次。後臺檢查恢復正常不會自動恢復控制權。
贖回只解除狀態鎖，獨立的人工鎖、系統鎖和團隊鎖仍然生效。
釋出域響應中的 `health` 包含狀態、檢查與到期時間、提供商身份、鎖定時間和釋放時間。

## 釋放後的釋出域舊包

安全鎖預設保留名稱兩個日曆年。[釋出域設定](settings.md)支援配置 1–100 個月或年，
修改僅影響之後的新鎖定。主動關閉仍採用獨立的 31 天保留期。
釋放後，新認領者須證明所有權並獲得管理員批准。批准時會重新檢查外部狀態。

歷史包（包括原先未登記到目錄的索引檔案）在重新認領後仍可下載，但禁止寫入。
釋出域認領獲批後，可以釋出新的包名。當前釋出域所有者可在舊包頁面申請恢復釋出許可權，
對應 `POST /api/tickets/maven-restorations`，由倉庫版主或系統管理員批准。
批准時重新核對當前認領和所有權，僅恢復該包，並將其繫結到釋出域當前所屬團隊。
映象包和永久棄用的包不能恢復。參見[工單與審核 API](tickets.md)。

認領準備會流式讀取磁碟或 S3 後設資料，時限為一分鐘。儲存錯誤或超時不會改變當前認領狀態。
待稽核的釋出繼續保留原稽核流程，不會被匯入公共目錄。

包頁面為管理員和 L3/L4 協作者提供管理釋出域團隊入口，開啟現有釋出域團隊頁。成員變更適用於該域下所有包，包括舊倉庫匯入的包。長座標與操作按鈕分別換行，製品和最新
POM 資訊使用完整內容寬度，依賴格式支援動畫切換與鍵盤操作。

鎖定視窗為當前資源自身的鎖提供直接解除手動鎖定操作。繼承限制需要在釋出域或全域性團隊中修改，系統安全鎖仍遵循已有的贖回與恢復流程。

Maven 列表和詳情均返回包的鎖定狀態，包括繼承限制。介面顯示鎖定標記，併為當前資源的手動鎖提供明確的解鎖入口。未鎖定表示移除此手動鎖，不會移除上級或系統限制。

所有鎖定 API 都支援 `reason: custom`，並要求非空的 `reason_text`，最多 256 個字元。可檢視資源的使用者可以看到這些純文本，內容不得包含控制字元。使用預置原因時省略
`reason_text`。

```json
{"mode":"write","reason":"custom","reason_text":"Awaiting source verification"}
```
