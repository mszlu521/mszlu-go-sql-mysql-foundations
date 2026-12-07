# SQL与MySQL课程源码

课程：[码神AI](https://www.mszlu.com/)。课程从数据库、表与连接开始，逐步讲字段、约束、参数化、筛选、关联、聚合、分页，再用Go保存和处理工单。

根目录是完成第12篇后的代码，用于与自己编写的项目对照。`11-client/` 是第11篇的查询版本；`04-schema.sql` 是正文四张业务表的结构，`sample-data.sql` 是完成操作练习并清理新增练习行后的六条工单及关联样本。数据均为教学构造。

## 环境与运行

使用Go 1.25.7、MySQL 8.0.16及以上版本，建议MySQL 8.4 LTS。驱动固定为 `github.com/go-sql-driver/mysql v1.10.1`，保留 `go.mod` 与 `go.sum`。

按课程建立独立练习库和受限账号，在终端设置 `DB_USER`、`DB_PASSWORD`、`DB_NAME`、`DB_ADDR`。密码不写入源码或命令参数。默认库名为 `mszlu_sql_lab`，地址为 `127.0.0.1:3306`；程序只接受本机回环地址。

```text
go run . list -customer 1 -limit 5
go run . get -id 101 -customer 1
go test -count=1 -v .
go vet ./...
```

测试需要已经完成课程样本准备、原六条工单保留，201、202操作练习已按正文清理，501、502空闲。不要向已有业务库导入这些SQL。测试只在成功创建501后清理它；编号已存在时停止，不覆盖原记录。

`sample-data.sql` 提供对照状态；不含DROP、TRUNCATE、账号、密码或全局授权。在一个自己新建且已确认空白的练习库中，可先建表再导入样本；已经跟随正文得到同一状态时不应再次导入。

## 工单命令

```text
go run . add -id 201 -customer 1 -title "课程无法开通"
go run . get -id 201 -customer 1
go run . complete -id 201 -customer 1
go run . complete -id 201 -customer 1
```

首次完成返回 `changed=true`，重复完成返回 `changed=false`，不改第一次的完成时间。所有读取与完成都保留客户条件；客户参数是本机练习筛选条件，未提供网站身份认证。

备份与恢复步骤见课程第12篇：使用 `mysqldump` 导出四张表，恢复到另一个新建的空库，再逐表核对数据。进程退出不删除MySQL记录；写入中断时先按原编号查询，不自动重发写入。

## 文件

- `database.go`：环境配置、字符集、连接池、期限与错误提示。
- `main.go`：命令行、列表查询、统一输出。
- `store.go`：新增、单条读取、条件完成。
- `main_test.go`：结果集、连接池、NULL、空列表与参数读取。
- `store_test.go`：新增、客户条件、重复编号、完成时间和失败无残留。
- `THIRD_PARTY_NOTICES.md`：依赖版本与许可证来源。
