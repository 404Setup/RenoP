---
title: 登入與令牌安全
order: 23
category: API 參考
description: 會話環境繫結、異地登入確認、常用地址與獨立令牌 IP 白名單
---

# 登入與令牌安全

## 瀏覽器會話環境

瀏覽器會話繫結顯示語言、語言列表、User-Agent 和可信代理提取的客戶端 IP。任一改變都會撤銷會話，
嘗試排入安全提醒郵件，返回 `401 SESSION_ENVIRONMENT_CHANGED`。語言頭分別為
`X-Renop-Display-Language` 和 `X-Renop-Languages`，跳轉時由環境 Cookie 保留。

## 異地登入確認

憑據及必需的 MFA 驗證通過後，陌生或高風險地址會觸發 `LOGIN_APPROVAL_REQUIRED`，不會建立會話。
安全郵件連結包含單次有效的挑戰，開啟頁面不會自動批准；使用者必須選擇允許或拒絕。
郵件入隊失敗返回 `503 LOGIN_APPROVAL_DELIVERY_FAILED`，不會繞過攔截。

| 方法和路徑                                           | 鑑權                 | protobuf 訊息及結果                                                         |
|:-----------------------------------------------------|:---------------------|:----------------------------------------------------------------------------|
| `POST /api/auth/login-approval`                      | 郵件中的單次挑戰     | `LoginApprovalRequest`，上限 4 KiB；`204` 成功、`400` 無效/過期、`429` 限流 |
| `GET /api/auth/profile/login-security`               | 當前賬號瀏覽器會話   | `LoginSecurityStatus`；`200`、`401`、`503`                                  |
| `GET /api/auth/profile/login-security?account=alice` | 系統管理員瀏覽器會話 | 相同響應；普通使用者檢視其他賬號返回 `403`                                  |

```json Decoded protobuf approval request
{"account":"alice","challenge":"<43-character-base64url-secret>","allow":true}
```

允許後僅信任相同語言、客戶端和 IP 環境 30 天，仍需密碼/MFA；拒絕後阻止該環境 24 小時。
未決定的挑戰 30 分鐘過期。常用地址需至少三個不同日期的成功登入，允許多個 IP，90 天不用會過期。
遠距離地址、附近但不同運營商的地址仍是陌生地址。代理、VPN、機房、濫用、蜜罐、病毒、釣魚等標籤阻止學習。
只有系統管理員可見精確座標、代理觀察和基於安全常用地址推斷的位置候選。
這些候選不是代理背後的真實 IP，也不證明使用者的物理位置。

## 獨立 API Token 白名單

`GET` 和 `PUT /api/auth/profile/api-tokens/:id/ip-policy` 僅允許令牌所有者的瀏覽器會話。
訊息為 `APITokenIPPolicy`；PUT 上限 32 KiB、最多 128 條規則。
不存在返回 `404`，無效規則返回 `400`，無許可權返回 `403`，所需查詢/持久化不可用返回 `503`。

```http Request
PUT /api/auth/profile/api-tokens/<token-id>/ip-policy HTTP/1.1
Content-Type: application/x-protobuf
Accept: application/x-protobuf

<binary APITokenIPPolicy>
```

```json Decoded protobuf policy
{"enabled":true,"common_nearby":false,"rules":[{"kind":"range","value":"127.0.0.1-127.1.1.1"},{"kind":"cidr","value":"127.0.0.1/16"},{"kind":"country","value":"DE"},{"kind":"asn","value":"AS15169"},{"kind":"geo","latitude":48.14,"longitude":11.58,"radius_km":50}]}
```

規則為 OR：`ip`、`cidr`、`range`、國家 ISO 程式碼 `country`、`region`、`city`、`district`、`asn`、`geo`。
地理名稱必須匹配 IP 資料庫欄位，缺失欄位不授予訪問許可權。`common_nearby` 允許安全 IP 在常用地址 100 km 內，
缺少座標時需城市/省區匹配。啟用但沒有規則會拒絕全部 IP，精確 IP/CIDR/範圍不依賴地理服務。
Bearer、包協議 Basic 和 Docker 派生憑據統一執行策略；Docker 會重查令牌許可權、停用、過期、輪換及白名單。
拒絕為 `403 API_TOKEN_IP_DENIED`。密碼不得放在 Docker 令牌介面的 URL 查詢引數中。

## 登出和日誌清理

`GET /api/auth/profile/retirement` 返回 `AccountRetirementPlan`；DELETE 接受不超過 1 KiB 的
`AccountRetirementRequest`，確認字串必須為使用者名稱。兩者僅允許賬號所有者的瀏覽器會話。
`409` 返回阻止登出的 protobuf 計劃，成功為 `204`。
歐洲 IP 分類觸發立即移除保留郵箱所有權、私有安全狀態、相關審計及賬號流量記錄；公開墓碑和產物歷史保留。
IP 分類不能代替居住地證明或運營方對刪除權的稽核。備份和外部服務的資料留存由部署方處理。
管理員資料庫清理支援超過 30 天的審計、活動、系統及流量扣除日誌，保留近期記錄和普通登出保護期，報告部分失敗。

## OAuth 擴充套件

配置支援有界的服務商特定 JSON `perms`、可選 POST/Bearer `logout_url` 及 `reuse_authorization`。
瀏覽器 end-session URL 不等同於服務端登出 URL。OIDC 可嘗試 `prompt=none`，失敗最多一次以新 state/PKCE
互動回退；不能強制第三方跳過所要求的授權確認。
`POST /api/auth/oauth/:provider/logout` 僅接受當前匹配服務商的 Cookie 會話，先撤銷本地會話，返回
`LogoutResponse` 或沒有外部證明時的 `204`。
`POST /api/auth/oauth/:provider/disconnect` 與刪除個人資料繫結都保留最後登入方式保護；斷開連線不是服務商全域性撤銷。
