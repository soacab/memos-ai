# Memos 部署指南

## 启动服务

```bash
docker compose up -d
```

启动后访问 http://localhost:5230 ，首次打开会引导你创建管理员账号。

## 停止服务

```bash
docker compose down
```

## 备份数据

数据存储在 `./data` 目录，直接复制即可：

```bash
cp -r ./data ./data-backup-$(date +%Y%m%d)
```

## 更新版本

```bash
docker compose pull
docker compose up -d
```
