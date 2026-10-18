---
title: 工單 API
order: 13
category: API 參考
description: 工單將反饋、建議、舉報、所有權轉讓與釋出審批合併為持久化流程。工單中心取代原稽核中心，保留已有任務 ID 與待發布內容。
---

# 工單 API

工單中心統一承載使用者反饋、功能建議、違規舉報、所有權轉讓及釋出審批等事務性流程。

## 適用範圍與憑據

所有工單介面均需在有效瀏覽器會話（`renop_session` Cookie）下呼叫，不支援使用 Basic 憑據或 API Token。
管理頁面入口為 `/account/tickets`。

倉庫版主可檢視所管轄範圍內的工單。系統管理員擁有全量檢視許可權。
T3/T4 團隊成員負責處理涉及本團隊的轉讓與建立流程。申請記錄內部關聯不可變賬號 ID。

工單處理流程採用嚴格的隱私保護與迴避機制：申請人無法檢視具體處理人員的身份欄位。
被舉報賬號即使擁有管理員許可權，亦無法檢視或處理針對自身的舉報，確保處理的公正性與匿名性。

待處理提醒根據當前審批階段自動推送。最終結果通過系統訊息及郵件通知申請人。
駁回或撤回不通知被舉報物件。舉報審計事件不記錄敏感身份資訊。

## 提交反饋、建議或舉報

POST /api/tickets 接受 `kind`（`feedback`、`suggestion` 或 `report`）、`title`（1–160 字元）、`body`（1–8000 字元）及可選的
`repository`。JSON 正文上限 48 KiB。每個賬號最多有 16 個待處理支援工單，每 24 小時最多新建 24 個。全部流程共享 4096
個待處理任務上限。

舉報還需 `target`：`format`、`repository`、`name` 及可選的 `version`。型別支援 `user`、`superteam`、`maven-domain`、`maven`、
`cargo`、`npm`、`docker`。全域性資源不填倉庫。包舉報必須匹配倉庫格式並滿足當前讀取許可權，可舉報其他使用者、可見的包或版本、釋出域及團隊。不能舉報自己的資源、隱藏資源，也不能重複提交相同的待處理舉報。

建立返回 `201`、工單及 `Location`，舉報物件的所有者按不可變賬號 ID 記錄。記錄 `upheld`
不會自動封禁賬號或鎖定包。記錄處罰成立前，應先使用現有管理功能執行相應處理。

```json
{"kind":"report","title":"Package report","body":"Please investigate this version.","target":{"format":"npm","repository":"npm","name":"@platform/tool","version":"1.0.0"}}
```

## 接管、升級與處理

POST /api/tickets/{id}/action 接受 `action`：`claim`、`release`、`escalate`、`process`、`complete` 或 `close`
。處理和審批前必須接管工單，原子接管後其他人員仍可檢視但不能處理。系統管理員可以用 `force: true`
接管版主佔用的工單，但不能搶佔尚未釋放工單的另一位系統管理員。

升級會釋放工單並限定下一位接管人為系統管理員。管理員也可升級給另一位管理員。每個工單最多升級三次，第三次升級後的接管人必須完成處理，不能再釋放、升級或被強制接管。團隊批准後會釋放接管狀態，等待倉庫階段的處理人接管。

支援工單的 `process` 記錄已處理狀態但不傳送最終通知，`complete` 完成工單，`close` 關閉工單。這些操作都需要 1–4096 字元的
`response`。反饋和建議的 `outcome` 為 `resolved`，舉報為 `upheld` 或 `dismissed`，關閉記錄為 `closed`。操作 JSON 上限 24
KiB。釋出與轉讓需接管後使用下方決策介面。

強制接管資格依據當前處理人的現有角色：晉升為管理員後立即受到保護，撤銷管理員許可權後可在未達到升級上限時被接管。

GET /api/tickets/{id} 返回有權檢視的詳情，以及根據當前許可權和接管狀態計算的 `actions` 陣列，介面據此顯示操作。接管衝突返回
`409`，錯誤碼為 `ticket_claim_required`、`ticket_occupied` 或 `ticket_escalation_limit`。

## 轉讓規則

申請人必須具有專案或釋出域的有效 L4 所有權，或當前擁有倉庫/系統管理許可權。轉讓到超級團隊時，申請人
還必須是目標團隊成員。稽核由該團隊 T3/T4 管理員或系統管理員完成。申請人自身具備稽核許可權時也可以處理。

轉讓只修改所有權繫結，不會複製或刪除包級成員。系統不接受兩個團隊之間的直接轉讓：應先將符合條件
的專案轉回個人所有，再提交新的轉入申請。

帶名稱空間的 Docker 映象和帶作用域的 npm 軟體包使用了團隊的不可變字首，因此不能轉回個人所有。
來自映象源的資源也不能轉讓。

## 釋出規則

Maven 倉庫可以關閉稽核、僅稽核新建制品的第一個版本，或稽核每個版本。啟用稽核後會關閉重新部署。
本地檔案會先寫入儲存，但在倉庫版主或系統管理員作出決定前不會進入公開索引。映象下載不進入稽核。

要求分離式 GPG 簽名時，系統會先完成簽名驗證，再建立釋出稽核。同一版本的校驗和、簽名和 Maven 後設資料
會合併到同一任務。最後一個檔案到達後的五秒靜默期內不能處理任務，以免客戶端仍在上傳。版本批准後會
被封存，不能繼續新增檔案。

npm 的 T2 成員始終先等待團隊 T3/T4 批准，且不佔用名稱。若倉庫啟用了建立稽核，同一任務會繼續轉交版主。
否則團隊批准會原子建立軟體包。最終批准會重新檢查倉庫許可權與當前團隊成員資格，再向申請人授予 L4。
`new_packages` 模式下，後續版本正常釋出。`every_version` 模式還會隱藏
每個 tarball，並在批准前保留有界的 manifest 與 dist-tag 載荷。映象內容不建立稽核任務。

Cargo 釋出會先儲存並隱藏 crate 歸檔，不修改 sparse index 與公共目錄。批准時先向兩處後設資料寫入不可變版本，
再開放歸檔。拒絕時刪除隱藏歸檔。`new_packages` 策略下，首個可見版本獲批前，該 crate 仍視為新包。映象獲取的
crate 不進入稽核流程。

Docker 的 T2 建立申請與 npm 一樣，依次經過團隊階段和可選的倉庫階段。最終批准會重新檢查本地與上游名稱衝突、
倉庫許可權和當前團隊成員資格，再預佔映象。`new_packages` 模式下，後續 Manifest 正常釋出。`every_version` 模式會將每個
Manifest 的
原始位元組儲存為有界虛擬檔案，批准前不寫入引用和標籤。稽核相同 Digest 的新標籤不會隱藏已有標籤，Manifest、
Blob 關聯、標籤和稽核結果在同一事務中寫入。映象源匯入不進入稽核流程。

## 查詢任務

GET /api/tickets 返回有界分頁。`view` 為 `reviewer` 或 `requested`。`status` 為 `unprocessed`、`in_progress`、
`processed`、`closed`、`completed` 或 `all`。`limit` 為 1–100，`offset` 不得為負。逗號分隔的 `types` 支援原流程資源型別以及
`support`、`user`、`superteam`、`maven-domain`、`maven`、`cargo`、`npm`、`docker`。

`ticket_status` 表示統一工單狀態，原 `status` 保留流程結果：`pending`、`approved`、`rejected` 或 `cancelled`
。歷史任務首次接管時寫入工單狀態。

響應包含 `tasks`、`total`、`limit`、`offset` 和最終使用的 `view`。每個任務保留來源、目標與當前稽核團隊字首、
申請人顯示名稱、時間、當前狀態及已完成的決策資訊。非空 `review_team_prefix` 表示任務由該團隊 T3/T4 處理。
T2 建立申請獲得團隊批准後會清除此欄位，並以 `pending` 狀態繼續等待倉庫稽核。
釋出任務還包含 `resource_version`、`file_count`、`total_size` 和最後檔案時間。
npm/Docker 顯式建立任務使用保留的 `resource_version` 值 `@create`，並通過同一檔案 API 提供有界 JSON 申請。

## 提交轉讓

POST /api/tickets/super-team-transfers 接受 `resource_type`、`repository`、`resource_key` 和
`target_team_prefix`。Maven 釋出域不傳 `repository`。Maven 製品的資源鍵採用 `groupId:artifactId`。
目標團隊為空表示申請轉回個人所有。

同一資源同時只能有一項所有權轉讓處於待稽核狀態，與申請轉入的目標無關。建立成功返回 `201 Created`、任務
正文及其 API 位置。

## 稽核檔案

GET /api/tickets/{id}/files 最多返回 256 個倉庫相對路徑，並包含穩定檔案標識、大小、上傳時間和關鍵檔案
標記。GET /api/tickets/{id}/files/{file_id} 流式返回一個被隱藏的檔案。只有申請人、當前稽核團隊
T3/T4、對應倉庫版主或系統管理員使用瀏覽器會話時可以訪問。

網頁稽核中心最多使用四個自適應下載任務，每次失敗會重試兩次。全部成功後，瀏覽器會按照標準倉庫路徑
生成 ZIP。仍有檔案失敗時，系統會分別開啟關鍵檔案，不會提供內容不完整的壓縮包。

## 處理或取消

當前處理人必須已接管此階段的工單。POST /api/tickets/{id}/decision 接受 `approved` 或 `rejected`。批准 T2
建立申請時，若仍需倉庫稽核，會返回同一
`pending` 任務並清空 `review_team_prefix`。否則直接完成建立。拒絕轉讓時必須提供不超過 512 個字元的理由。
拒絕釋出時必須提供 `reason_code`，可選值為 `invalid_metadata`、`quality`、`policy_violation`、`copyright`、
`malware` 或 `custom`。自定義理由最多 505 個字元。批准時會先寫入對應引擎的版本後設資料再開放檔案，拒絕時會刪除隱藏檔案。

DELETE /api/tickets/{id} 允許申請人撤回待處理的支援、所有權轉讓或 Maven 恢復申請，關閉工單並阻止後續決策。釋出任務不能通過此介面取消，併發最終決策不能重複修改資源。

## 錯誤處理

失敗響應通過 `X-Renop-Error-Code` 提供穩定錯誤碼。`400` 表示篩選、資源標識或決策無效。`403` 表示
缺少所有權、目標團隊成員資格或稽核許可權。`404` 表示任務或檔案不存在。`409` 表示已有相同申請、任務已經
完成、所有權已變化、轉讓受到限制，或釋出仍在接收檔案。

客戶端應翻譯已註冊的錯誤碼，不應直接顯示響應正文。

## 恢復重新認領的 Maven 包

`POST /api/tickets/maven-restorations` 要求當前釋出域 L4 所有者的有效 `renop_session` Cookie：

```json
{"resource_type":"maven_artifact","repository":"releases","resource_key":"com.example:demo"}
```

成功返回 HTTP `201` 和狀態為 `pending` 的 `maven_restore` 任務。已有相同待處理申請時返回 `409`。
對應倉庫版主和系統管理員可見此任務，使用已有的決策和取消介面。
批准會在事務中核對認領狀態、有效所有權和獨立鎖定，再恢復釋出許可權及當前釋出域團隊繫結。
認領狀態變化會取消過期申請。拒絕或取消申請會保留包的限制和下載。
每個賬號最多有 64 個待處理申請，全域性最多 4096 個。此類任務不提供稽核檔案包下載。

舉報視窗提供垃圾內容、濫用、惡意軟體、版權、冒充身份及其他問題等可編輯的主題。自己的個人主頁隱藏舉報入口，服務端仍按不可變賬戶
ID 獨立拒絕自我舉報。工單型別與範圍選擇器複用設定中的帶標籤控制元件。

## 會話訊息與請求限制

列表初始使用 `status=all`。重新開啟工單中心會清除之前的篩選。

GET /api/tickets/{id}/messages 按時間順序返回最新 50 條訊息。`limit` 支援 1–100。將響應頭 `X-Renop-Next-Cursor` 作為
`before` 可讀取更早的訊息。POST /api/tickets/{id}/messages 接收最多 16384 字元的 `body`，JSON 請求上限為 24
KiB。提交時重新檢查會話與工單許可權，已關閉工單不接受新評論。每個賬號每分鐘最多 20 條、每小時最多 200 條評論，每個工單最多
1000
條。支援工單建立另有每十分鐘六項限制。請求入口分別限制讀取和寫入，超限返回 `429` 和 `review_limit`。
