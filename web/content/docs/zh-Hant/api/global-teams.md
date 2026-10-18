---
title: 超級團隊
order: 12
category: API 參考
description: 不可變共享字首、T1-T4 成員許可權、邀請與賬戶上限
---

# 超級團隊

超級團隊是例項級協作身份。每個團隊擁有一個不可變字首，各儲存引擎可引用該字首，而無需把團隊成員複製到軟體包
成員列表。團隊與成員關係在內部繫結不可變賬戶 ID，API 響應僅顯示使用者名稱。

## 角色與所有權

角色許可權逐級累積。T1 按軟體包可見性提供讀取許可權。T2 可釋出和維護版本，也可申請以團隊身份建立 npm 軟體包或
Docker 映象，此類申請必須由 T3/T4 成員批准。T3 可管理 T1/T2 成員並直接建立軟體包。T4 擁有團隊配置，並可授予 T3/T4。

團隊必須始終保留至少一位 T4。T3 不能修改其他 T3/T4，也不能授予這兩個角色。系統管理員無需加入即可管理所有
團隊，但管理員新增成員時仍會檢查目標賬戶的加入上限。管理員新增自己時不會產生無意義的訊息。

## 專案與釋出域繫結

GET /api/super-teams/eligible 預設返回當前賬戶至少擁有 T3 的團隊。`minimum_role` 可請求 T1-T4。npm 與 Docker
建立介面會請求 T2，使符合條件的成員能夠提交稽核任務。名稱中含斜槓的 Docker 映象必須選擇與第一段路徑一致的
團隊。帶作用域的 npm 包必須選擇與去掉 `@` 後的作用域一致的團隊。無字首 Docker 映象與無作用域 npm 包仍可歸個人所有。

T2 建立申請不會預佔軟體包名稱。T3/T4 團隊批准是第一階段。若倉庫還啟用了新包稽核，同一任務隨後轉交倉庫
版主，名稱在最終批准前始終可用。該順序保證團隊許可權與倉庫稽核都不能繞過對方。

Cargo crate、Maven 製品和 Maven 釋出域使用同一繫結。最終許可權取軟體包顯式許可權與團隊對映許可權中的較高值，團隊成員
不會被複制到軟體包成員表。團隊仍擁有專案或釋出域時不可刪除，必須先完成轉讓或移除。
L4 所有者在 `/account/tickets` 提交轉讓，由稽核團隊 T3/T4 管理員或系統管理員進行一次性處理。

## 上限

全域性預設值存放在 `super_teams.create_limit` 與 `super_teams.join_limit`，預設分別為建立五個團隊、加入二十個團隊。
自己擁有的團隊會同時計入兩種用量。

當前賬戶通過 GET /api/super-teams/limits 讀取有效上限和用量。管理員通過 GET
/api/super-teams/users/{username}/limits 與 PUT /api/super-teams/users/{username}/limits 讀取或修改個人覆蓋值。
`-1` 表示繼承全域性值，零表示禁止對應操作。全域性值通過 GET /api/settings/super-teams 與 PUT
/api/settings/super-teams 配置。

## 團隊生命週期

GET /api/super-teams 返回按字首排序的分頁結果。普通賬戶只能看到自己加入的團隊，系統管理員可檢視全部團隊。
POST /api/super-teams 保留字首，並將建立者設為 T4。字首長度為 2–64，只能包含小寫字母、數字、連字元或下劃線，
首尾必須為字母或數字，建立後不可修改。

GET /api/super-teams/{prefix} 返回團隊資料與僅含使用者名稱的成員列表。PUT /api/super-teams/{prefix} 修改名稱和描述。
DELETE /api/super-teams/{prefix} 刪除團隊，並在同一事務中取消待處理邀請。

## 成員流程

POST /api/super-teams/{prefix}/members 接受一至二十個使用者名稱和一個 T1-T4 角色。普通團隊管理員會建立七天有效、只能
處理一次的訊息中心邀請。系統管理員則立即新增有效賬戶。

PUT /api/super-teams/{prefix}/members/{username} 修改角色。DELETE /api/super-teams/{prefix}/members/{username}
移除成員或退出團隊。POST /api/super-teams/invitations/{id}/{decision} 處理邀請（`accept` 或 `reject`），
具備冪等性，不可重複處理。

## API Token 邊界

超級團隊路由要求 `team:manage`，精確目標使用 `global/{prefix}`。賬戶上限讀取要求 `account:read`，個人覆蓋介面要求
`admin:users`，全域性設定要求 `admin:settings`。帶精確目標的 Token 無法列出全部團隊，也不能建立目標外的字首。

管理失敗會返回穩定的 `X-Renop-Error-Code` 與受限的通用正文。客戶端應依據 HTTP 狀態和已登記錯誤碼處理，不應直接
顯示響應文本。

## 資源鎖定

系統管理員和全域性版主（`canmoderate:*`）可使用有效的瀏覽器會話 Cookie 鎖定團隊。僅有倉庫版主許可權不能修改全域性團隊。API
Token
不能管理鎖定。

- `PUT /api/super-teams/{prefix}/locks`
- `DELETE /api/super-teams/{prefix}/locks`

```json
{"mode":"read","reason":"abuse"}
```

兩種模式都會凍結團隊資料、成員變更、接受邀請、配額覆蓋、所有權轉移，以及繫結資源的建立與修改。`write` 保留下載。`read`
向非成員隱藏團隊，並僅允許有權工作人員和已有所有者、協作者（包括 T1 成員）檢視包後設資料，所有人均無法讀取檔案內容。成員列表與角色級別保持不變。Maven
釋出域所屬團隊的鎖定也覆蓋未入索引的路徑。獨立驗證的子釋出域保持自身許可權。

團隊列表和詳情返回公開的 `locks`，詳情中的 `moderator` 表示當前請求的版主許可權，不授予團隊管理權。賬戶頁和公共頁顯示本地化原因及工作人員控制。DELETE
接受 `{}`，僅移除手動鎖定，系統鎖定獨立保留。被鎖定的寫入返回 `423` 和 `X-Renop-Error-Code: resource_locked`。被隱藏的資源返回
`404`。解除鎖定後恢復保留的許可權，但其他有效鎖定仍然生效。
