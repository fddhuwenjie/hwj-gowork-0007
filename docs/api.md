# 航标蓄电池更换记录服务 API 文档

所有接口返回 JSON 格式。

## 1. 登记航标

**POST** `/beacons`

请求体：
```json
{
  "name": "航标名称",
  "location": "地理位置"
}
```

响应（201）：
```json
{
  "id": "beacon_xxxx",
  "name": "航标名称",
  "location": "地理位置",
  "created_at": "2025-01-01T00:00:00Z"
}
```

## 2. 登记电池批次

**POST** `/batteries`

请求体：
```json
{
  "batch_number": "批次号",
  "production_date": "2024-01-01T00:00:00Z",
  "expiry_date": "2026-01-01T00:00:00Z"
}
```

响应（201）：
```json
{
  "id": "battery_xxxx",
  "batch_number": "批次号",
  "production_date": "2024-01-01T00:00:00Z",
  "expiry_date": "2026-01-01T00:00:00Z",
  "status": "available"
}
```

## 3. 报废电池

**POST** `/batteries/{id}/scrap`

路径参数：`id` - 电池ID

响应（200）：
```json
{
  "status": "scrapped"
}
```

## 4. 安装电池

**POST** `/installations`

请求体：
```json
{
  "beacon_id": "beacon_xxxx",
  "battery_id": "battery_xxxx",
  "installed_at": "2025-01-01T00:00:00Z"
}
```

若省略 `installed_at`，则使用当前时间。安装时会自动结束该航标上旧的活跃记录。

响应（201）：
```json
{
  "id": "install_xxxx",
  "beacon_id": "beacon_xxxx",
  "battery_id": "battery_xxxx",
  "installed_at": "2025-01-01T00:00:00Z"
}
```

## 5. 拆下电池

**POST** `/installations/{id}/remove`

路径参数：`id` - 安装记录ID

请求体：
```json
{
  "removed_at": "2025-06-01T00:00:00Z",
  "reason": "更换新电池"
}
```

若省略 `removed_at`，则使用当前时间。拆下时间不得早于安装时间。

响应（200）：
```json
{
  "status": "removed"
}
```

## 6. 查询即将到期的在用电池

**GET** `/installations/expiring?days=30`

查询参数：`days` - 向前查看的天数，默认30，必须为非负整数。

响应（200）：
```json
[
  {
    "installation_id": "install_xxxx",
    "beacon_id": "beacon_xxxx",
    "beacon_name": "航标名称",
    "battery_id": "battery_xxxx",
    "batch_number": "批次号",
    "expiry_date": "2025-06-06T00:00:00Z",
    "days_remaining": 5
  }
]
```

## 错误响应

所有错误均返回 JSON：
```json
{
  "error": "错误描述"
}
```

常见状态码：400（参数/业务规则错误）、404（资源不存在）、500（内部错误）。
