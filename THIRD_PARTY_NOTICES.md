# 第三方依赖

本课程应用代码调用以下未修改的上游Go模块。依赖由Go模块工具获取，仓库不复制其源码。

| 模块 | 固定版本 | 上游许可证 |
| --- | --- | --- |
| github.com/go-sql-driver/mysql | v1.10.1 | Mozilla Public License 2.0，见[上游LICENSE](https://github.com/go-sql-driver/mysql/blob/v1.10.1/LICENSE) |
| filippo.io/edwards25519 | v1.2.0，驱动间接依赖 | BSD 3-Clause，见[上游LICENSE](https://github.com/FiloSottile/edwards25519/blob/v1.2.0/LICENSE) |

MySQL是单独安装的外部服务；本仓库不分发MySQL服务端或客户端二进制。Go标准库随Go工具链提供。示例客户姓名、example.test邮箱、工单和订单均为教学数据。
