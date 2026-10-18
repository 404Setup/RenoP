---
title: 釋出配額
order: 18
category: API 參考
description: 使用者與超級團隊的週期釋出限制
---

# 釋出配額

釋出配額限制本地上傳的檔案數量、總大小和完整專案釋出次數。新安裝預設每月允許 600 個檔案、40 MiB 與
20 次釋出。系統管理員可以修改全域性預設值，也可以為單個使用者或超級團隊配置獨立值。

## 策略

`period` 可設為 `day`、`week`、`month` 或 `lifetime`，迴圈週期的邊界統一使用 UTC。只有物件獨立配置允許將上限設為零，
此時對應操作會被禁止。僅管理員可配置的 `unlimited` 會停止該物件的配額消耗。提交空物件可恢復全部
全域性預設值。

長期（`lifetime`）配額累計用量且不會自動重置，仍然執行所有已配置的上限。
其 `period_start` 和 `period_end` 均為 `0`。定時清理和伺服器重啟不會清除長期用量。
切換為迴圈週期不會刪除已累計的長期用量。切換回長期時繼續使用原有累計值。
迴圈週期內的用量不會追溯計入長期累計值。

## 所有權

個人專案消耗釋出使用者的配額。繫結到超級團隊的軟體包或 Maven 釋出域只消耗對應團隊的配額。所有權轉移
隻影響後續釋出，不遷移歷史用量。來自上游映象的下載與目錄更新不會消耗釋出配額。

## 用量統計

Cargo 與 npm 每個成功版本統計一個儲存檔案和一次完整發布。Docker 在提交 manifest 時統計 manifest、
配置與層描述符，並計為一次釋出。Maven 對每個客戶端 PUT 統計一個檔案，在 POM 被接受時統計一次專案
釋出。純檔案引擎的每個 PUT 統計一個檔案和一次釋出。服務端生成的索引與校驗檔案不會單獨增加用量。

併發上傳時系統會提前進行額度預留，上傳成功後計入正式用量，失敗或超時的預留將自動釋放。
響應資料中同時包含當前已用量與活躍預留額度，確保額度控制準確。

## 介面

```http
GET /api/publication-quota
GET /api/publication-quota/users/{username}
PUT /api/publication-quota/users/{username}
GET /api/publication-quota/super-teams/{prefix}
PUT /api/publication-quota/super-teams/{prefix}
GET /api/settings/publication-quota
PUT /api/settings/publication-quota
```

當前使用者可以讀取自己的狀態，超級團隊成員可以讀取團隊狀態。只有系統管理員可以讀取其他使用者、調整
獨立配置、啟用 `unlimited` 或修改全域性預設值。

## 強制執行

當超出配額限制時，介面返回 `429 Too Many Requests`，並通過 `X-Renop-Error-Code` 指明超限型別
（`publication_file_quota`、`publication_byte_quota` 或 `publication_count_quota`）。
配額檢查在使用者身份認證、儲存庫許可權校驗與釋出前置規則通過後執行。
