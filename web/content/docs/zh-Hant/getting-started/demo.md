---
title: 演示模式
order: 5
category: 快速開始
description: 使用預設資料展示功能並保持資料只讀
---

# 演示模式

通過 `--demo` 啟動，首次啟動時生成獨立的演示資料庫，隨後以只讀方式展示。登入表單自動填寫 `admin` / `12345678`
。預設覆蓋賬號、會話、團隊、Maven/Cargo/npm/Docker 軟體包、檔案後設資料、稽核、工單、配額、通知、統計、審計日誌和發件記錄。

```bash
./renop --demo
./renop --demo --demo-temp
```

使用 `--demo --demo-temp` 可儲存系統設定和儲存庫定義。修改會保留。重新啟動時只傳 `--demo` 即恢復只讀展示。單獨使用
`--demo-temp` 會被拒絕。兩種模式都禁止其他賬號或內容修改，也禁止寫入日誌。

預設使用 `renop-demo.db` 和 `renop-demo-settings.db`，分別可由 `RENOP_DEMO_DATABASE` 和 `RENOP_DEMO_SETTINGS_DB`
指定路徑，與正常例項資料獨立。已有演示資料會保留，包括空的儲存庫集合。只建立資料庫，不生成軟體包、索引或日誌檔案，因此不提供軟體包下載和文件預覽。登入會話儲存在有界程序記憶體中，預設會話記錄不能用於認證。

`GET /api/demo` 返回二進位制 protobuf `DemoInfo`，包含 `enabled`、`temporary` 和公開演示憑據。正常模式不返回憑據。禁止的修改返回
`403` 和 `demo_read_only`，不可用的檔案返回 `demo_file_unavailable`。不啟動郵件、映象、維護和更新後臺任務。
