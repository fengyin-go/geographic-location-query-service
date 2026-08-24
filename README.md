# 地理位置服务（geo-location）

一个基于纯 Go 标准库（`net/http`，零第三方依赖）的地理位置后端：地点（Place）、区域（Region，层级树）、坐标点（Coordinate / POI）、地理围栏（Geofence）四类实体，内置 Haversine 球面距离计算、最近地点检索、半径内检索、点是否落入围栏判断与区域树构建。

## 运行

```bash
cd origin
go run ./cmd/server
# 默认监听 :8080，可用 PORT / ADDR 覆盖
```

## API 一览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/places | 创建地点 |
| GET | /api/places | 分页列表（category/keyword 筛选） |
| GET | /api/places/{id} | 地点详情 |
| PUT | /api/places/{id} | 更新地点 |
| DELETE | /api/places/{id} | 删除地点 |
| GET | /api/places/nearest?lat=&lng=&n= | 最近 N 个地点 |
| GET | /api/places/within?lat=&lng=&radius= | 半径内地点 |
| POST | /api/regions | 创建区域 |
| GET | /api/regions | 分页列表（parent_id/level/keyword） |
| GET | /api/regions/tree | 完整区域树 |
| GET | /api/regions/{id} | 区域详情 |
| GET | /api/regions/{id}/descendants | 后代区域 |
| PUT | /api/regions/{id} | 更新区域 |
| DELETE | /api/regions/{id} | 删除区域（有子区域则拒绝） |
| POST | /api/coordinates | 创建坐标点 |
| GET | /api/coordinates | 全部坐标点 |
| GET | /api/coordinates/{id} | 坐标点详情 |
| PUT | /api/coordinates/{id} | 更新坐标点 |
| DELETE | /api/coordinates/{id} | 删除坐标点 |
| GET | /api/coordinates/by-place/{placeID} | 地点关联坐标点 |
| GET | /api/coordinates/nearest?lat=&lng=&n= | 最近 N 个坐标点 |
| POST | /api/geofences | 创建围栏 |
| GET | /api/geofences | 全部围栏 |
| GET | /api/geofences/{id} | 围栏详情 |
| PUT | /api/geofences/{id} | 更新围栏 |
| DELETE | /api/geofences/{id} | 删除围栏 |
| GET | /api/geofences/check?lat=&lng= | 命中该点的围栏列表 |
| GET | /api/stats/places | 地点汇总统计 |

## 距离计算

使用 Haversine 公式计算两点球面距离（单位米），地球平均半径取 6371000 米。经纬度分别限定在 `[-90,90]` 与 `[-180,180]` 范围内。

## 统一响应

```json
{ "code": 0, "message": "ok", "data": { } }
```
