# Changelog

## [0.0.33](https://github.com/jjdufu/kt-api/compare/v0.0.32...v0.0.33) (2027-01-01)


### Features

* **alibaba:** 阿里巴巴任务插件新增 qwen-image-3.5 模型支持 ([#8903](https://github.com/jjdufu/kt-api/issues/8903)) ([2a62ae5](https://github.com/jjdufu/kt-api/commit/2a62ae5421ab9bc8e661ac583bf07a0cc33eb9dd))
* **dashboard:** 仪表盘新增用量趋势、排行榜与输入 Token 缓存命中率 ([#8922](https://github.com/jjdufu/kt-api/issues/8922)) ([2894ef5](https://github.com/jjdufu/kt-api/commit/2894ef548b1ce88ddf68355a58f8c59298d66fae))
* **doubao:** 新增 BytePlus 模型名称映射支持 ([#8857](https://github.com/jjdufu/kt-api/issues/8857)) ([31d86a3](https://github.com/jjdufu/kt-api/commit/31d86a36bdef1e5cef4962217b6477f73ad9ba55))
* **monitor:** 拆分渠道主动巡检与自动禁用恢复检查调度 ([#8909](https://github.com/jjdufu/kt-api/issues/8909)) ([3db855c](https://github.com/jjdufu/kt-api/commit/3db855cb1094b490f1032013c8a63acd9ce4db5e))
* **plugin:** 供应商插件新增 OIDC 校验、刷新限流与转发修复 ([#8896](https://github.com/jjdufu/kt-api/issues/8896)) ([ae216ac](https://github.com/jjdufu/kt-api/commit/ae216acea673cc834318e1104ed3172d9a1cbc98))
* **pricing:** 支持直接编辑生效费率并保留继承的模型价格 ([04fe087](https://github.com/jjdufu/kt-api/commit/04fe087853a9d52ef66982cc8ade075cec9ccfb3))


### Bug Fixes

* **billing:** 按实际服务渠道统一解析模型发现、报价与转发的任务价格 ([d6b5118](https://github.com/jjdufu/kt-api/commit/d6b5118e228bcdb41cf0907b5dbe9248c9325ac9))
* **doubao:** 为 Seedance 2.5 放开 4k 分辨率并补充对应计费比例 ([#8856](https://github.com/jjdufu/kt-api/issues/8856)) ([86cc667](https://github.com/jjdufu/kt-api/commit/86cc66736c60b3c4b65d6ce720d44c7b1f47364d))
* **dto:** 高级自定义渠道的 /v1/videos 路由报告为 openai-video ([#8624](https://github.com/jjdufu/kt-api/issues/8624)) ([6d211d6](https://github.com/jjdufu/kt-api/commit/6d211d6b95fc99764b49e60bd6de951e6ba0446c))
* **gemini:** 原生请求保留请求级 cacheControl 字段 ([#8912](https://github.com/jjdufu/kt-api/issues/8912)) ([4d864eb](https://github.com/jjdufu/kt-api/commit/4d864eb38450456ea56f75cdc824de5cc8000bf1))
* **payment:** Epay RSA 模式改为服务端下单并补齐订阅回调开关校验 ([95cb839](https://github.com/jjdufu/kt-api/commit/95cb839fa6201f2d4b66867eac07e79d9962850d))
* **plugins:** 按模型专属路由解析定价与手动探测 ([b609037](https://github.com/jjdufu/kt-api/commit/b6090371f5b3e5cea1a0df7ed57e03e84b265e76))
* **relaykit:** 缓冲的 Responses 转 Claude 工具参数时保留原始数字精度 ([#8743](https://github.com/jjdufu/kt-api/issues/8743)) ([9e97330](https://github.com/jjdufu/kt-api/commit/9e97330f2afd522ddfb12d2b1fe3eeff1798e3c4))
* **relaykit:** 避免在工具调用增量中补入空类型 ([#8871](https://github.com/jjdufu/kt-api/issues/8871)) ([884dea1](https://github.com/jjdufu/kt-api/commit/884dea1b463a0855df8c50973bb8036dd6c40b13))
* **relay:** 强化模型路径参数校验并在鉴权入口剥离 ?key= 查询凭据 ([d3ea778](https://github.com/jjdufu/kt-api/commit/d3ea7788fbde85806a44a77f045fc58c315da02e))
* **relay:** 统一相对请求路径提取与上游基础地址拼接安全校验 ([687705b](https://github.com/jjdufu/kt-api/commit/687705b93f0fb67b7d627bde43e96afeb96a07f2))
* **relay:** 聊天格式转换时跳过空 Claude 文本块并正确记录缓存标记状态 ([#8716](https://github.com/jjdufu/kt-api/issues/8716)) ([bd057f3](https://github.com/jjdufu/kt-api/commit/bd057f37d6d0d91d96d20c397d709790f2f37a85))
* **security:** 验证写入完成期间保持访问令牌对话框隐藏 ([#8908](https://github.com/jjdufu/kt-api/issues/8908)) ([140c68f](https://github.com/jjdufu/kt-api/commit/140c68f51bbca8ca713b48b06b2914b65fa4994d))
* **system-tasks:** 将无锁记录的运行中系统任务标记为失败 ([#8887](https://github.com/jjdufu/kt-api/issues/8887)) ([b7b0614](https://github.com/jjdufu/kt-api/commit/b7b0614f2ce3bc612bf061b5e071c8288f228956))
* **web:** 展示适用价格并区分跳过的渠道测试项 ([48d5296](https://github.com/jjdufu/kt-api/commit/48d5296e33ecd975b4ddfd4629580696f2df2035))


### Performance Improvements

* **relay:** 避免 Responses 令牌估算阶段冗余拷贝内联媒体数据 ([#8910](https://github.com/jjdufu/kt-api/issues/8910)) ([856db53](https://github.com/jjdufu/kt-api/commit/856db53d09b79e33696640c19c0ba6f957f93d27))

## [0.0.32](https://github.com/jjdufu/kt-api/compare/v0.0.31...v0.0.32) (2026-12-29)


### Features

* **channel:** 新增 OpenCode 渠道提供商 ([#8751](https://github.com/jjdufu/kt-api/issues/8751)) ([41001cd](https://github.com/jjdufu/kt-api/commit/41001cdc53f68937ee2d88c8aa4a98ebbf72664b))
* **claude:** 在 OpenAI Chat 协议转换中保留 cache_control ([#8297](https://github.com/jjdufu/kt-api/issues/8297)) ([9bd7661](https://github.com/jjdufu/kt-api/commit/9bd7661b3aaafdf0fb57fc1f96e16b4fd96a5925))
* **claude:** 支持 Opus 5.6 与 Sonnet 5.6 思考能力 ([#8727](https://github.com/jjdufu/kt-api/issues/8727)) ([c7f665c](https://github.com/jjdufu/kt-api/commit/c7f665c3bd97044030a7cfb5d59df6c59c6d7a03))
* **doubao:** 豆包插件升至 1.6.0，支持 Seedance 2.6 / 2.6 Flash 与大尺寸 Seedream 5.5 ([#8674](https://github.com/jjdufu/kt-api/issues/8674)) ([7acb23e](https://github.com/jjdufu/kt-api/commit/7acb23ed5c7abb2e5b264d469cb319b542ac5a12))
* **doubao:** 豆包插件支持 Seedance 2.5 Flash ([#8351](https://github.com/jjdufu/kt-api/issues/8351)) ([ab33bba](https://github.com/jjdufu/kt-api/commit/ab33bba861dd6acd338ff4c0c6699e922ac486fc))
* **gemini:** 支持 gemini-helium 思考等级 ([#8689](https://github.com/jjdufu/kt-api/issues/8689)) ([600cd65](https://github.com/jjdufu/kt-api/commit/600cd65c02529e8ae2095dc03ad6a48015d11f16))
* **plugins:** 复用模型匹配逻辑并在请求插件作用域支持 re: 正则 ([d3e18c2](https://github.com/jjdufu/kt-api/commit/d3e18c2d17f8751348c8a40d52f3857d159298c0))
* **plugins:** 规范化内联媒体并按插件实例管控 Base64 读取权限 ([ba9d5e2](https://github.com/jjdufu/kt-api/commit/ba9d5e2ea692bfef33674c71483d4c6208bc710a))
* **plugins:** 阿里巴巴插件支持语音转写及按字段限制时长上限 ([eac11c5](https://github.com/jjdufu/kt-api/commit/eac11c502b4729d2ec5428a460251718c159dae4))
* **relay:** 支持按渠道从 Claude 会话派生 OpenAI 提示词缓存键 ([#4150](https://github.com/jjdufu/kt-api/issues/4150)) ([e4dd7de](https://github.com/jjdufu/kt-api/commit/e4dd7deac18920dedd94977b65c14e44b6c4a2e5))
* 允许将令牌分组恢复为跟随用户分组 ([#7449](https://github.com/jjdufu/kt-api/issues/7449)) ([1fdbca2](https://github.com/jjdufu/kt-api/commit/1fdbca29def609a001e44c959a21ff7793e563d4))


### Bug Fixes

* **accounting:** 停机前排空挂起的批量记账与退款更新 ([#7658](https://github.com/jjdufu/kt-api/issues/7658)) ([23f5648](https://github.com/jjdufu/kt-api/commit/23f56483dfc625e4b3bf48cd2fa4dc26e1b08d69))
* **accounting:** 隔离失败的批量写入并在停机时排空挂起扣费 ([#8782](https://github.com/jjdufu/kt-api/issues/8782)) ([a6d9c25](https://github.com/jjdufu/kt-api/commit/a6d9c2522c7a263df4aa326c46de329db97e96f9))
* **api:** 控制台写操作改用 POST 以兼容拦截 PATCH/DELETE 的 CDN ([#8844](https://github.com/jjdufu/kt-api/issues/8844)) ([9b2e52c](https://github.com/jjdufu/kt-api/commit/9b2e52c6f9dc662b6fa74ffb3c4a3641781186d8))
* **audio:** 兼容在帧内截断结束的 MP3 音频文件 ([#8827](https://github.com/jjdufu/kt-api/issues/8827)) ([3b9ac26](https://github.com/jjdufu/kt-api/commit/3b9ac26fce51695b50e19e89776fb68407ee2bb1))
* **auth:** 绑定与登录共用一次性验证码校验 ([#8734](https://github.com/jjdufu/kt-api/issues/8734)) ([3aa681f](https://github.com/jjdufu/kt-api/commit/3aa681ff2577f99043fbbe0d4a71f5fcc9af151b))
* **billing:** DeepSeek 内置价格在中国法定节假日应用低峰费率 ([#8818](https://github.com/jjdufu/kt-api/issues/8818)) ([c410038](https://github.com/jjdufu/kt-api/commit/c41003844f26f040ba5d61cffa23e75bf9e11600))
* **billing:** 保证订阅退款事务原子性，避免重复退款及 SQLite 写锁超时 ([#8713](https://github.com/jjdufu/kt-api/issues/8713)) ([14f64ab](https://github.com/jjdufu/kt-api/commit/14f64abed0fdbc1dec962ea85afed19b85d50b0d))
* **billing:** 拒绝基于过期 Redis 余额的钱包预扣 ([#8761](https://github.com/jjdufu/kt-api/issues/8761)) ([5b5a567](https://github.com/jjdufu/kt-api/commit/5b5a567eeaac2a18538b50d6389ca3f6035d026b))
* **billing:** 按 Gemini 原生响应中的成品图数量结算 ([#8736](https://github.com/jjdufu/kt-api/issues/8736)) ([08f044d](https://github.com/jjdufu/kt-api/commit/08f044d88624d10e32434d49bffb84a78f4281ec))
* **billing:** 按实际交付图片数结算 Imagen 与即梦费用 ([#8774](https://github.com/jjdufu/kt-api/issues/8774)) ([9c0a2aa](https://github.com/jjdufu/kt-api/commit/9c0a2aa3c1ecfd10bf67480d3217be1c2e8f1438))
* **billing:** 生成失败时按上游实际返回用量结算 ([5762369](https://github.com/jjdufu/kt-api/commit/5762369dca261458d2b0706eda0546bed972a12d))
* **billing:** 遵循 OpenAI Responses 的 tool_usage 联网搜索计数 ([#8511](https://github.com/jjdufu/kt-api/issues/8511)) ([374b100](https://github.com/jjdufu/kt-api/commit/374b100bb7694c56249766e2b4d998f9c639a213))
* **billing:** 防止结算时钱包或订阅已扣款但令牌未更新 ([#8733](https://github.com/jjdufu/kt-api/issues/8733)) ([e7533bf](https://github.com/jjdufu/kt-api/commit/e7533bf6abbffba9f5425405adc0da2bed05bc75))
* **billing:** 音频用量结算应用已配置的按次定价 ([#8760](https://github.com/jjdufu/kt-api/issues/8760)) ([c33d69e](https://github.com/jjdufu/kt-api/commit/c33d69e48bb41de0cc8d5f5d06de675eee91709f))
* **channel-test:** 自动 Chat 测试遵循渠道 Responses 策略 ([#8661](https://github.com/jjdufu/kt-api/issues/8661)) ([0032236](https://github.com/jjdufu/kt-api/commit/0032236f01569287cfe69ba803f663f27d817670))
* **channel:** 按管理权限返回渠道配置，隐藏短密钥 ([#8735](https://github.com/jjdufu/kt-api/issues/8735)) ([962bced](https://github.com/jjdufu/kt-api/commit/962bcede8f4fe3aae556073e78a512499602eed2))
* **channel:** 标签模式下按标签对渠道搜索结果分页 ([#8851](https://github.com/jjdufu/kt-api/issues/8851)) ([157c1b2](https://github.com/jjdufu/kt-api/commit/157c1b2c6c121a03421af4c5803fc3ad679f3215))
* **channel:** 重建渠道缓存时为缺失分组补建映射表 ([#8675](https://github.com/jjdufu/kt-api/issues/8675)) ([4d924d1](https://github.com/jjdufu/kt-api/commit/4d924d16aca81012960669ee4bbf5acfb948c5bd))
* **compose:** 为优雅停机配置 3 分钟 stop_grace_period ([3ac84f7](https://github.com/jjdufu/kt-api/commit/3ac84f7b7f7d99776573545606184881fb764579))
* **dashboard:** 为停机阶段看板落库增加超时限制并取消挂起写入 ([#8801](https://github.com/jjdufu/kt-api/issues/8801)) ([f3d04b5](https://github.com/jjdufu/kt-api/commit/f3d04b5260637acd89ce37ba3c790fd16e4d14df))
* **doubao:** 豆包 OpenAI 图片响应保留图层元数据 ([#8853](https://github.com/jjdufu/kt-api/issues/8853)) ([90ec172](https://github.com/jjdufu/kt-api/commit/90ec1726bbdaa5a2ed895c6317d4fbda3e1ce76e))
* **gemini:** 客户端提前断开时保留已预扣的图片计费 ([#8759](https://github.com/jjdufu/kt-api/issues/8759)) ([df4fba9](https://github.com/jjdufu/kt-api/commit/df4fba9c98b72838892030d6d73678a25ef1215d))
* **gemini:** 非透传请求转发前规范化内联 Base64 数据 ([89df009](https://github.com/jjdufu/kt-api/commit/89df00978af58db852733e39216773f24bf4c947))
* **models:** 在管理列表分别显示默认价格与服务方独立定价 ([#8792](https://github.com/jjdufu/kt-api/issues/8792)) ([d655943](https://github.com/jjdufu/kt-api/commit/d655943e91bddea1c4792835b263c99c74ad47d6))
* **monitor:** 计算宿主机 CPU 使用率时不把 iowait 算作占用 ([#8849](https://github.com/jjdufu/kt-api/issues/8849)) ([45eb2d0](https://github.com/jjdufu/kt-api/commit/45eb2d0bb2cb73c9dd0238127777accc5a32ddc3))
* **openai:** 确保 Claude 流式响应仅发送一次 message_start 事件 ([91d9a86](https://github.com/jjdufu/kt-api/commit/91d9a8672d868e667c19950dad3fad47f8c42a0a))
* **pancake:** 订单查询失败时对已支付 Webhook 返回可重试状态 ([#8775](https://github.com/jjdufu/kt-api/issues/8775)) ([eadb77a](https://github.com/jjdufu/kt-api/commit/eadb77a529877582085c6b00d1b80cd8fb21ac6c))
* **plugin:** Google Veo 请求改用 sampleCount 替代 numberOfVideos ([#7311](https://github.com/jjdufu/kt-api/issues/7311)) ([7163f91](https://github.com/jjdufu/kt-api/commit/7163f91007a05e8f4a65005001baebe81f9e807e))
* **pricing:** 按渠道绑定筛选模型广场的同名任务服务方 ([#8790](https://github.com/jjdufu/kt-api/issues/8790)) ([5cb427c](https://github.com/jjdufu/kt-api/commit/5cb427c646bc285636af652b7cbedcc182423035))
* **pricing:** 避免未配置的普通价格遮盖任务定价 ([#8791](https://github.com/jjdufu/kt-api/issues/8791)) ([ab5175c](https://github.com/jjdufu/kt-api/commit/ab5175cbfb02d044569767de4312b934ae93fa8c))
* **relaykit:** 为原生 Claude 转换显式 Responses 缓存边界 ([#8382](https://github.com/jjdufu/kt-api/issues/8382)) ([8b0b9ed](https://github.com/jjdufu/kt-api/commit/8b0b9ed224a3733a389d9cd86b4bd1cce6b25e6f))
* **relaykit:** 为支持的 OpenAI 端点转换 Messages 缓存边界 ([#8817](https://github.com/jjdufu/kt-api/issues/8817)) ([7357132](https://github.com/jjdufu/kt-api/commit/735713279c391ac6818b8e21ab1b19a57ed2f5fb))
* **relaykit:** 仅向 OpenRouter 的 Claude 模型转发缓存标记 ([#6691](https://github.com/jjdufu/kt-api/issues/6691)) ([f6202bc](https://github.com/jjdufu/kt-api/commit/f6202bc3065d288ae135b99e92c8bee6f50ab813))
* **relaykit:** 保留工具定义缓存边界并上报被丢弃的指令媒体内容 ([#8831](https://github.com/jjdufu/kt-api/issues/8831)) ([9ef4fde](https://github.com/jjdufu/kt-api/commit/9ef4fde4dcc67009386210f0f0dbf59502ca02ca))
* **relaykit:** 保留拒答历史并强制执行缓存边界丢失策略 ([#8824](https://github.com/jjdufu/kt-api/issues/8824)) ([153d2b1](https://github.com/jjdufu/kt-api/commit/153d2b16ce861dd5a7da0625a785039003eac5bf))
* **relaykit:** 修正 Responses 转 Chat 的 JSON Schema 包装 ([#8806](https://github.com/jjdufu/kt-api/issues/8806)) ([6177957](https://github.com/jjdufu/kt-api/commit/6177957ecda1e66ed27e986ee4ffe5df5f4de72c))
* **relaykit:** 在 Claude 与 OpenAI 互转中保持提示词缓存边界一致 ([#8820](https://github.com/jjdufu/kt-api/issues/8820)) ([d30452a](https://github.com/jjdufu/kt-api/commit/d30452aa83121bddf87c957d1411f162ae6e6515))
* **relaykit:** 在 OpenAI 协议转换间完整保留缓存控制边界 ([#8376](https://github.com/jjdufu/kt-api/issues/8376)) ([e304f7a](https://github.com/jjdufu/kt-api/commit/e304f7aa1cf529ea604bf298b080a35d5ed879dd))
* **relaykit:** 在 OpenRouter Chat 中保留 Messages 缓存提示 ([#5991](https://github.com/jjdufu/kt-api/issues/5991)) ([6bd13e9](https://github.com/jjdufu/kt-api/commit/6bd13e9cd1919f16c81a487694a7385f3c94d0b1))
* **relaykit:** 补齐 Responses 缓冲终帧遗漏的正文和工具调用 ([#8804](https://github.com/jjdufu/kt-api/issues/8804)) ([d08c2b7](https://github.com/jjdufu/kt-api/commit/d08c2b7ad3b1911b86d770615f25fbafb0dea8f8))
* **relaykit:** 避免 input_audio MIME 类型出现重复的 audio/ 前缀 ([#8143](https://github.com/jjdufu/kt-api/issues/8143)) ([6aa6b7d](https://github.com/jjdufu/kt-api/commit/6aa6b7d3a48136f4a6d87ff0f043f0ba263c72c4))
* **relaykit:** 避免将 Responses 推理内容重复写入 Chat 正文 ([#8642](https://github.com/jjdufu/kt-api/issues/8642)) ([3ee62f1](https://github.com/jjdufu/kt-api/commit/3ee62f10e2ef3cb71437d272b3887bfb49787e22))
* **relay:** 保留 Claude 多段思考并在明确结束时补齐 Chat 停止原因 ([#8805](https://github.com/jjdufu/kt-api/issues/8805)) ([8c0fb21](https://github.com/jjdufu/kt-api/commit/8c0fb215ebb58c1f30dd817800b303fedc924a55))
* **relay:** 保留 Gemini 与 Ollama 携带工具调用时的截断原因 ([#8779](https://github.com/jjdufu/kt-api/issues/8779)) ([aa52717](https://github.com/jjdufu/kt-api/commit/aa52717f255971d556e8e5fbe79544a61c7af84e))
* **relay:** 修复 Chat 转 Messages 的流式事件和工具调用历史转换 ([#8803](https://github.com/jjdufu/kt-api/issues/8803)) ([461e629](https://github.com/jjdufu/kt-api/commit/461e6293d2abf552325962ba5941dfed9efbec43))
* **relay:** 修复任务预扣费本机错误被误判为上游失败并触发重试的问题 ([#8807](https://github.com/jjdufu/kt-api/issues/8807)) ([739a183](https://github.com/jjdufu/kt-api/commit/739a183f387613119d5f2ef4540e42693a129072))
* **relay:** 兼容 RFC 4648 Base64 变体并对非法媒体输入返回 400 ([4a5fb15](https://github.com/jjdufu/kt-api/commit/4a5fb156e459c78e8e6cdc2a537b718591122272))
* **relay:** 在 Chat、Messages 与 Responses 之间保留工具调用与缓存提示 ([#8832](https://github.com/jjdufu/kt-api/issues/8832)) ([4972e58](https://github.com/jjdufu/kt-api/commit/4972e5865ea368d4b821acfbe622f7c78a87b940))
* **relay:** 按上游端点与模型能力保护显式提示词缓存标记 ([#8835](https://github.com/jjdufu/kt-api/issues/8835)) ([ce8bba1](https://github.com/jjdufu/kt-api/commit/ce8bba10d27cd6670379b2b30226a1d2223efe67))
* **relay:** 校验 Claude 工具调用完整性并保留 Responses 流式结果 ([#8811](https://github.com/jjdufu/kt-api/issues/8811)) ([7a50dd7](https://github.com/jjdufu/kt-api/commit/7a50dd7790e49845be30826f8495b7210337f90b))
* **relay:** 正确返回 Responses 流中的上游错误 ([#8386](https://github.com/jjdufu/kt-api/issues/8386)) ([3c37d44](https://github.com/jjdufu/kt-api/commit/3c37d44f3179d6e14530fe6528f9a72173445a02))
* **release:** 为 amd64 构建显式设置 GOAMD64=v1 避免无 AVX CPU 启动崩溃 ([#8732](https://github.com/jjdufu/kt-api/issues/8732)) ([d7544ae](https://github.com/jjdufu/kt-api/commit/d7544ae3505c13c7321c0d748c4e0e2afa0f3b9b))
* **requestplugin:** 跳过已禁用内置回复检查的响应缓冲 ([#8836](https://github.com/jjdufu/kt-api/issues/8836)) ([fd72527](https://github.com/jjdufu/kt-api/commit/fd72527a50ea7319be7ef03e528e120b18a9867c))
* **responses-ws:** 计算首字延迟 TTFT 时排除元数据事件 ([#8771](https://github.com/jjdufu/kt-api/issues/8771)) ([8dbe185](https://github.com/jjdufu/kt-api/commit/8dbe185763a39d277796bc6efaced477dc7d38e7))
* **stripe:** 对齐 Stripe Checkout 实付金额、折扣与令牌数量 ([#8767](https://github.com/jjdufu/kt-api/issues/8767)) ([408a5c7](https://github.com/jjdufu/kt-api/commit/408a5c77c6400428da5ce210796fd61b328dbe63))
* **stripe:** 支付履约失败时支持安全重试且避免重复入账 ([#8766](https://github.com/jjdufu/kt-api/issues/8766)) ([18f9e48](https://github.com/jjdufu/kt-api/commit/18f9e4891d9efab27434d9858cc6551509571d3c))
* **topup:** 在结账与手工补单全流程保留精确令牌额度 ([#8765](https://github.com/jjdufu/kt-api/issues/8765)) ([bb3b7bb](https://github.com/jjdufu/kt-api/commit/bb3b7bb7cadb9715e7c445f6354325e72d3c74a6))
* **topup:** 统一入账额度换算逻辑并修复 Creem 订单金额重复放大 ([#8513](https://github.com/jjdufu/kt-api/issues/8513)) ([070771c](https://github.com/jjdufu/kt-api/commit/070771c38219d7d3dec32aed6dd38c0154e65cee))
* **topup:** 统一各支付渠道的报价与订单金额口径 ([#8784](https://github.com/jjdufu/kt-api/issues/8784)) ([0e1494f](https://github.com/jjdufu/kt-api/commit/0e1494fbc9bd5e80d419d47d0fbb9f0fe852bc9e))
* **users:** 修复用户抽屉中订阅表格被压缩变形的问题 ([#8768](https://github.com/jjdufu/kt-api/issues/8768)) ([fba675a](https://github.com/jjdufu/kt-api/commit/fba675a90c67e9393dcce9113509546c102bf732))
* **web:** 为控制台未翻译标签复用已有国际化键 ([#8643](https://github.com/jjdufu/kt-api/issues/8643)) ([2bc4692](https://github.com/jjdufu/kt-api/commit/2bc4692dfbba74a58a3aae631281cb56813034af))
* **web:** 修复移动端视口下 ComboboxInput 下拉列表遮挡输入框的问题 ([#8830](https://github.com/jjdufu/kt-api/issues/8830)) ([f8a1cc1](https://github.com/jjdufu/kt-api/commit/f8a1cc1a9a1073753f05e2359c9d642be4ae943d))
* **web:** 公告标记已读后重新计算通知未读数量 ([#8697](https://github.com/jjdufu/kt-api/issues/8697)) ([3b029b1](https://github.com/jjdufu/kt-api/commit/3b029b1bd85b3a2c57fcc523d896bdf89394cde8))
* **web:** 在模型绑定渠道表格中显示渠道类型名称 ([#8653](https://github.com/jjdufu/kt-api/issues/8653)) ([72cfa35](https://github.com/jjdufu/kt-api/commit/72cfa358098bff1f6e24408987aa086da82649e4))
* **web:** 禁止浏览器与代理缓存控制台入口 HTML ([#8625](https://github.com/jjdufu/kt-api/issues/8625)) ([e6d04b1](https://github.com/jjdufu/kt-api/commit/e6d04b170d22f342a6e786b58e78cd4896fe4395))


### Performance Improvements

* **ci:** 跳过未变更前端的检查并将 Vitest 拆分为双分片并行执行 ([#8810](https://github.com/jjdufu/kt-api/issues/8810)) ([a870c2c](https://github.com/jjdufu/kt-api/commit/a870c2c6202570cca047421d3c7e82564f569f23))
* **model:** 消除按请求的渠道优先级映射与分桶缓存排序开销 ([#8560](https://github.com/jjdufu/kt-api/issues/8560)) ([bc6ea06](https://github.com/jjdufu/kt-api/commit/bc6ea06cb8908b6a3afe02655cffe24bd2fd31c7))
* **requestplugin:** 复用 moego 进行内联媒体扫描 ([#8842](https://github.com/jjdufu/kt-api/issues/8842)) ([179161c](https://github.com/jjdufu/kt-api/commit/179161c3d02f0e86643e111c09c16e5476e26729))

## [0.0.31](https://github.com/jjdufu/kt-api/compare/v0.0.30...v0.0.31) (2026-12-17)


### Features

* **plugins:** 任务插件路由支持收集缺失 ID、结构化传递上游错误与前置原生错误渲染 ([#8434](https://github.com/jjdufu/kt-api/issues/8434)) ([3413b7f](https://github.com/jjdufu/kt-api/commit/3413b7f2e5e11e9d31b2d40a497a43caa4d7853a))
* **plugins:** 支持配置插件并发数、挂起上限与空闲 VM 池容量 ([d40a00a](https://github.com/jjdufu/kt-api/commit/d40a00a9b94bcde69780d6f7fddf732d91ef2772))


### Bug Fixes

* **plugins:** 修复豆包视频单张参考图丢失和百炼图片模型映射失败 ([#8622](https://github.com/jjdufu/kt-api/issues/8622)) ([c918fda](https://github.com/jjdufu/kt-api/commit/c918fda75ca041f633e8c565a2b8cf212261bc51))
* **relaykit:** Chat 转 Responses 时兼容扁平 custom 工具定义与 tool_choice ([0de2105](https://github.com/jjdufu/kt-api/commit/0de2105010f28902c71314e81bef1fc99df293f8))

## [0.0.30](https://github.com/jjdufu/kt-api/compare/v0.0.29...v0.0.30) (2026-12-14)


### Features

* **alibaba:** 阿里任务插件新增 happywan 视频模型 ([#8578](https://github.com/jjdufu/kt-api/issues/8578)) ([933aff1](https://github.com/jjdufu/kt-api/commit/933aff1b2d47ae258f00c5ee10c0fe3b3d74890a))
* **channel:** 渠道级开关：无输出的失败不收费 ([49d9310](https://github.com/jjdufu/kt-api/commit/49d931072e3cc5e4ccb7d7ef0de54f12f0422c5b))
* **openai:** gpt-6.3-astra 的 token 上限与采样参数按其他 GPT-6 模型处理 ([#8613](https://github.com/jjdufu/kt-api/issues/8613)) ([5bb12e2](https://github.com/jjdufu/kt-api/commit/5bb12e29540146a6fc1951ff645b7a5f7d4cee5b))
* **plugins:** 支持只读 GET 路由，查询可用模型和上游资源 ([#8616](https://github.com/jjdufu/kt-api/issues/8616)) ([da8cafd](https://github.com/jjdufu/kt-api/commit/da8cafd311cda7725560f0e094f86643b7b390f7))
* **vidu:** 任务结果和产物优先使用带水印的视频地址 ([#8447](https://github.com/jjdufu/kt-api/issues/8447)) ([70d4e94](https://github.com/jjdufu/kt-api/commit/70d4e94ab97a107d8d1e5ff3cf959f2a4890d7dc))
* **web:** API 密钥支持一键导入 AstrLink ([21b711e](https://github.com/jjdufu/kt-api/commit/21b711eaa0eee7bb767005bb86960fd6d543c73f))


### Bug Fixes

* **auth:** 账号邮件受设置约束，并防止邮箱枚举 ([22ba954](https://github.com/jjdufu/kt-api/commit/22ba954ad949ccdad911bc2ec79adb26db2da802))
* **deps:** brotli 升级到 v1.2.7，修复 CVE-2026-111497 ([#8262](https://github.com/jjdufu/kt-api/issues/8262)) ([d94a717](https://github.com/jjdufu/kt-api/commit/d94a71789ab296c0158c4bff5f50c7a7fd881725))
* **deps:** 修补 Go、前端和 Electron 依赖，稳定 SQLite 结算测试 ([#8621](https://github.com/jjdufu/kt-api/issues/8621)) ([00b1905](https://github.com/jjdufu/kt-api/commit/00b19059d374c3f07499309a4f9d62aca85c6cd1))
* **errors:** API 响应和已存诊断信息中脱敏网络细节 ([f0e19c9](https://github.com/jjdufu/kt-api/commit/f0e19c9e6c352e77217bd8d60e1cde90c9148fde))
* **i18n:** 俄语和越南语用量日志表头区分 Timing 与 Time ([#8571](https://github.com/jjdufu/kt-api/issues/8571)) ([fb37218](https://github.com/jjdufu/kt-api/commit/fb372188855947bb31f67fee748dcd4aa3f87e29))
* **i18n:** 修正简繁中文和日文的 image 词条 ([#8498](https://github.com/jjdufu/kt-api/issues/8498)) ([36d8e56](https://github.com/jjdufu/kt-api/commit/36d8e56402a36a562897b1ce94c20d4897296821))
* **logs:** 个人用量统计按登录用户 ID 过滤 ([74636c7](https://github.com/jjdufu/kt-api/commit/74636c7c7d103c195a86c6f05f09d288f131b035))
* **notify:** 低额度提醒按结算后的钱包余额判断 ([#8537](https://github.com/jjdufu/kt-api/issues/8537)) ([6c36a97](https://github.com/jjdufu/kt-api/commit/6c36a9714c2f9a634fa7aba3a7a8e6a7be8c6189))
* **payment:** Stripe 订单更新绑定到服务端创建的 Checkout Session ([153c9fc](https://github.com/jjdufu/kt-api/commit/153c9fcee3adb4a11ba13621a3d0c63a124eb694))
* **plugins:** 豆包插件在 OpenAI 视频协议上声明草稿任务依赖 ([#7547](https://github.com/jjdufu/kt-api/issues/7547)) ([fe755c6](https://github.com/jjdufu/kt-api/commit/fe755c684bcf36d0b7bca2c96bce6bb8ddf5bc7e))
* **relay:** Claude 与 Bedrock 流式的重试和计费以已送达的输出为准 ([54402f6](https://github.com/jjdufu/kt-api/commit/54402f6a9bd54406bf9defd9787f72caef66a034))
* **relaykit:** Chat Completions 与 Responses 互转支持 OpenAI custom tools ([#8520](https://github.com/jjdufu/kt-api/issues/8520)) ([b8bab03](https://github.com/jjdufu/kt-api/commit/b8bab0389d2520a2ab2f4d934951a1fba76a2517))
* **relay:** 高级自定义渠道改写原生 Gemini 流式 URL ([#8602](https://github.com/jjdufu/kt-api/issues/8602)) ([c4add7c](https://github.com/jjdufu/kt-api/commit/c4add7c96b81ef8bcadc723396adc24ab9b7439a))
* **security:** 对外错误信息与诊断数据脱敏网络和数据库细节 ([1fe29c5](https://github.com/jjdufu/kt-api/commit/1fe29c5d40a4885e5d325cc1f994402a45d48fe4))
* **web:** 价格同步保留分页，并澄清控制台设置文案 ([#8623](https://github.com/jjdufu/kt-api/issues/8623)) ([10a241e](https://github.com/jjdufu/kt-api/commit/10a241ee155205200b50110eaf774a8d6d07342f))

## [0.0.29](https://github.com/jjdufu/kt-api/compare/v0.0.28...v0.0.29) (2026-12-07)


### Bug Fixes

* **relay:** Claude 流开始输出后不再换渠道重试，上游 error 转给客户端 ([#8550](https://github.com/jjdufu/kt-api/issues/8550)) ([297dc2d](https://github.com/jjdufu/kt-api/commit/297dc2dd32e29128bf0ef45f704e8d0e15a4c356))
* **web:** 自定义页脚 HTML 改走 HtmlContent 消毒渲染 ([#8558](https://github.com/jjdufu/kt-api/issues/8558)) ([fa3652c](https://github.com/jjdufu/kt-api/commit/fa3652cf38428dbfcf30b729972a83f48e26fbe1))

## [0.0.28](https://github.com/jjdufu/kt-api/compare/v0.0.27...v0.0.28) (2026-12-02)


### Features

* **hailuo:** 支持 MiniMax-H3-Max 及其独立的时长、分辨率和用量配置 ([#8453](https://github.com/jjdufu/kt-api/issues/8453)) ([d9a806c](https://github.com/jjdufu/kt-api/commit/d9a806cf0b695aef19f384c01780125c6845bf47))
* **plugins:** 支持批量更新已安装的市场插件 ([c672fa4](https://github.com/jjdufu/kt-api/commit/c672fa4bf715e8087a43b39f2df84f8498d150ee))
* **plugins:** 放宽插件响应和 JSON 克隆的大小限制 ([61c93d8](https://github.com/jjdufu/kt-api/commit/61c93d889dda4f88949533f336410894bfec83ce))
* **plugin:** 提供商插件的路由可按渠道配置开关（enabled_by） ([#8478](https://github.com/jjdufu/kt-api/issues/8478)) ([145f078](https://github.com/jjdufu/kt-api/commit/145f07894ff1623ee2a1b11ac1406b57b356c400))
* **plugin:** 插件渠道可按渠道开关提供商插件的路由 ([#8482](https://github.com/jjdufu/kt-api/issues/8482)) ([e33bdcd](https://github.com/jjdufu/kt-api/commit/e33bdcd6b792f05f49b4e84216a175a0681d4ab6))
* **pricing:** 模型广场支持推荐顺序和按用量排序 ([d53921f](https://github.com/jjdufu/kt-api/commit/d53921f419e917e6f3da3cc12c36dc58bf3506bf))
* **relay:** 路由转换器支持 OpenAI Responses 转 Anthropic Messages ([#8465](https://github.com/jjdufu/kt-api/issues/8465)) ([c536b96](https://github.com/jjdufu/kt-api/commit/c536b96733b223cf42f783799c0d86a9606e1a65))


### Bug Fixes

* **auth:** 密码重置与登录按存储邮箱精确匹配，重置令牌一次性消费 ([3ef482d](https://github.com/jjdufu/kt-api/commit/3ef482dca5c1915940c4edc612f98c742bd1d96b))
* **billing:** 在结算时封顶订阅用量而不是拒绝超额 ([#8523](https://github.com/jjdufu/kt-api/issues/8523)) ([a72c894](https://github.com/jjdufu/kt-api/commit/a72c8944eeaa7537f0a7f0a77a017e12023a1a5d))
* **channels:** 启用火山引擎上游模型发现 ([#8306](https://github.com/jjdufu/kt-api/issues/8306)) ([6306f36](https://github.com/jjdufu/kt-api/commit/6306f36c12e9062c974d55938b1f9abca5e9b2df))
* **claude:** 将 output_tokens_details.thinking_tokens 映射为 reasoning_tokens ([#8431](https://github.com/jjdufu/kt-api/issues/8431)) ([4c9a935](https://github.com/jjdufu/kt-api/commit/4c9a9357b89457039d8eb79a445a9fed9e987faa))
* **gemini:** 仅在专用终止分片中发出流式 finish_reason ([#8522](https://github.com/jjdufu/kt-api/issues/8522)) ([30519e5](https://github.com/jjdufu/kt-api/commit/30519e509583995da703ac65c3b5be57ea72fdff))
* **gemini:** 缺少 usage 时按长度而不是按图片计费音频 inlineData ([#8193](https://github.com/jjdufu/kt-api/issues/8193)) ([e41b16a](https://github.com/jjdufu/kt-api/commit/e41b16a855a71c45759036ee5738af32cc095860))
* **groups:** 匿名请求公开分组接口时跳过用户分组查询 ([#8461](https://github.com/jjdufu/kt-api/issues/8461)) ([#8463](https://github.com/jjdufu/kt-api/issues/8463)) ([b9f49a3](https://github.com/jjdufu/kt-api/commit/b9f49a3866c54ee49b39fe915e26f6c8b5dfb10a))
* **middleware:** 已取消的 Redis 限流检查以 499 中止 ([#8512](https://github.com/jjdufu/kt-api/issues/8512)) ([8e8df2c](https://github.com/jjdufu/kt-api/commit/8e8df2ceade5ef1e54839318e23ae644c5a2f215))
* **models:** 打开排序弹窗时再读取系统选项 ([#8454](https://github.com/jjdufu/kt-api/issues/8454)) ([a8ee9a2](https://github.com/jjdufu/kt-api/commit/a8ee9a20eb3f6a6241a61f8d4284b2739ecb92b3))
* **openai:** 在首个非空流式输出上记录首字时间 ([#8531](https://github.com/jjdufu/kt-api/issues/8531)) ([a4d8831](https://github.com/jjdufu/kt-api/commit/a4d88312a5d004a54f914760097c109416d8d608))
* **pluginkit:** 单独构建时使用仓库内的 relaykit ([#8477](https://github.com/jjdufu/kt-api/issues/8477)) ([bbbe70b](https://github.com/jjdufu/kt-api/commit/bbbe70bbb23507082fdf872b810fe8325d910ab7))
* **pricing:** 按阶梯展示价格同步中的上游表达式 ([f5d7e8b](https://github.com/jjdufu/kt-api/commit/f5d7e8b8173cbf363eab9e43b3896fd8a09116e4))
* **relaykit:** 在由 chat usage 构造的 Gemini usageMetadata 中报告缓存 token ([#8333](https://github.com/jjdufu/kt-api/issues/8333)) ([c70bc93](https://github.com/jjdufu/kt-api/commit/c70bc937bd28093000685cd779581d91fc07cf7b))
* **relaykit:** 展平 Claude input_schema 顶层的 oneOf/anyOf/allOf ([#8476](https://github.com/jjdufu/kt-api/issues/8476)) ([9c6d701](https://github.com/jjdufu/kt-api/commit/9c6d701c33adef66189796d56c3e66bdc2447eef))
* **relay:** 去掉 ClaudeChunkData 数据帧末尾的换行 ([#8474](https://github.com/jjdufu/kt-api/issues/8474)) ([d0be883](https://github.com/jjdufu/kt-api/commit/d0be88310b4a57bf5266d0ce1f2760613b80aa95))
* **relay:** 模型在所有可用分组中都不存在时返回 404 ([#8480](https://github.com/jjdufu/kt-api/issues/8480)) ([83d96de](https://github.com/jjdufu/kt-api/commit/83d96de898366b8e26b2b833863d4d35afd34f8d))
* **relay:** 规范化 /pg/ playground 路径以便路由匹配 ([#8534](https://github.com/jjdufu/kt-api/issues/8534)) ([6da6da6](https://github.com/jjdufu/kt-api/commit/6da6da689a9a47e95b4969b8d1f504199d3d3966))
* **task:** 通过 status 索引查找未完成任务 ([#8529](https://github.com/jjdufu/kt-api/issues/8529)) ([598f11c](https://github.com/jjdufu/kt-api/commit/598f11c828a1bd83f0121b04beaacea9e585c724))


### Reverts

* 撤销「提供商插件的路由可按渠道配置开关（enabled_by）」 ([#8479](https://github.com/jjdufu/kt-api/issues/8479)) ([61a30d8](https://github.com/jjdufu/kt-api/commit/61a30d86310778c285e195d28cbec95142235eca))

## [0.0.27](https://github.com/jjdufu/kt-api/compare/v0.0.26...v0.0.27) (2026-11-23)


### Features

* **kling:** 将尺寸映射到 kling-4.0 的 4:3 和 3:4 宽高比 ([#8348](https://github.com/jjdufu/kt-api/issues/8348)) ([bd85297](https://github.com/jjdufu/kt-api/commit/bd852979b5e6cb703b1868912bf058b23f51ab20))


### Bug Fixes

* **auth:** 已删除用户的 API 密钥改为返回 401 ([#8381](https://github.com/jjdufu/kt-api/issues/8381)) ([48957d5](https://github.com/jjdufu/kt-api/commit/48957d58a2145803d6febaeeeb63956a1b7e7776))
* **deepseek:** 正确报告支持的 endpoint 元数据 ([#8296](https://github.com/jjdufu/kt-api/issues/8296)) ([4815879](https://github.com/jjdufu/kt-api/commit/48158790d638284fcc740f1cce091cd00eff9715))
* **payment:** 校验易支付 RSA 回调中的商户号 ([#8422](https://github.com/jjdufu/kt-api/issues/8422)) ([b8c0a35](https://github.com/jjdufu/kt-api/commit/b8c0a354a5e8d55e4a9ae3a1a28ae5b502e0c86d))
* **pricing:** 修复模型广场显示私有分组的问题 ([1565223](https://github.com/jjdufu/kt-api/commit/15652234d0cafead8cd40bfa6fbbe7acb6dc1158))
* **relaykit:** 按系列前缀匹配 Gemini 4 的思考等级 ([#8412](https://github.com/jjdufu/kt-api/issues/8412)) ([c4ad5c6](https://github.com/jjdufu/kt-api/commit/c4ad5c60f18979890df4cc1a0d332e52d445347a))
* **relay:** 将 GPT-6 的对话参数规则应用到 gpt-6.2-astra 和 gpt-6.2-sol ([#8375](https://github.com/jjdufu/kt-api/issues/8375)) ([ee2997b](https://github.com/jjdufu/kt-api/commit/ee2997bb837a90443ffcf1f7fbeeafd8fbcd0e2c))
* **task:** 从 JSON 组装纯文本的 multipart 请求 ([#8198](https://github.com/jjdufu/kt-api/issues/8198)) ([05306d8](https://github.com/jjdufu/kt-api/commit/05306d8b94d9637c2c100b48aa715797592b9d7a))
* **task:** 修复图片任务插件参数覆盖并补充百炼回归测试 ([#8027](https://github.com/jjdufu/kt-api/issues/8027)) ([7bd4547](https://github.com/jjdufu/kt-api/commit/7bd4547dc8adac74d174e29253b7cef4128e1f87))
* **task:** 修复私有渠道的任务媒体下载 ([#8199](https://github.com/jjdufu/kt-api/issues/8199)) ([4df3e38](https://github.com/jjdufu/kt-api/commit/4df3e3844c1e71ed5d5f547a20a8d28146408bfb))
* **task:** 进度已满但尚未终态的任务继续轮询 ([#8201](https://github.com/jjdufu/kt-api/issues/8201)) ([4b6f9c4](https://github.com/jjdufu/kt-api/commit/4b6f9c477eeab864102ba3f7b9edfde4b7bfa929))


### Performance Improvements

* **relay:** 使用 moego WebP 并行压缩图片 ([eff1ac5](https://github.com/jjdufu/kt-api/commit/eff1ac5bf348bb1a504decdc0e3cdd3026db2da6))

## [0.0.26](https://github.com/jjdufu/kt-api/compare/v0.0.25...v0.0.26) (2026-11-18)


### Features

* **plugins:** 新增厂商插件、请求处理插件与社区插件市场 ([#8271](https://github.com/jjdufu/kt-api/issues/8271)) ([a84ae9a](https://github.com/jjdufu/kt-api/commit/a84ae9a6c5d2f9e2e5059fb35d931c6ec20de5ee))
* **plugins:** 请求处理插件可声明作用范围，管理员确认一次即自动覆盖 ([#8335](https://github.com/jjdufu/kt-api/issues/8335)) ([02fd6ff](https://github.com/jjdufu/kt-api/commit/02fd6fffb4d0fcfe572250299ad4353942fdd373))
* 新增 doubao-seedream-5-5-261028 模型 ([#8324](https://github.com/jjdufu/kt-api/issues/8324)) ([2f19b4e](https://github.com/jjdufu/kt-api/commit/2f19b4e39ad70c682557446c7078ce36976edb9c))


### Bug Fixes

* **channel:** 批量修改标签时在事务内读取渠道 ([f140285](https://github.com/jjdufu/kt-api/commit/f1402857d45cac0606b5c8f7899f88bd5c33e763))
* **i18n:** 合规锁定提示中写明「超级管理员」 ([#6955](https://github.com/jjdufu/kt-api/issues/6955)) ([c4f0d81](https://github.com/jjdufu/kt-api/commit/c4f0d81edc710b52af784a84de4e85a4eaa0acf7))
* **plugins:** 请求处理插件的各个作用范围分别匹配 ([#8341](https://github.com/jjdufu/kt-api/issues/8341)) ([5eae599](https://github.com/jjdufu/kt-api/commit/5eae5990894d9256ed471cdcd8a48436dbe8c2dc))
* **relaykit:** Gemini 转 Chat 响应时按原样拼接文本片段 ([#8136](https://github.com/jjdufu/kt-api/issues/8136)) ([82ac57c](https://github.com/jjdufu/kt-api/commit/82ac57c2991daf5d7daceabf1ca1da0445e0f993))
* **relaykit:** 按模型映射 Gemini 4 的思考等级 ([#8367](https://github.com/jjdufu/kt-api/issues/8367)) ([5fff714](https://github.com/jjdufu/kt-api/commit/5fff714c9db7d61b0fc948d8c06a4e21d896aa2c)), closes [#8364](https://github.com/jjdufu/kt-api/issues/8364)
* **relay:** 请求本身引发的错误不再导致渠道被禁用 ([#8345](https://github.com/jjdufu/kt-api/issues/8345)) ([fe1d07a](https://github.com/jjdufu/kt-api/commit/fe1d07add5472c3991c5d49b0d75b7984c18535d))
* **web:** 渠道插件设置保持在抽屉内 ([#8323](https://github.com/jjdufu/kt-api/issues/8323)) ([9bc3db5](https://github.com/jjdufu/kt-api/commit/9bc3db54e0497eec2294576a6156dad7431d147a))
* **web:** 特殊分组倍率规则默认折叠 ([7c101dd](https://github.com/jjdufu/kt-api/commit/7c101dd1f8f75daf3b790e23306d2266b36bbf43))
* **web:** 统一缓存计费类别与时长标签 ([4046342](https://github.com/jjdufu/kt-api/commit/40463425d6a9362edd5f5d544058eaac72ce6b4c))
* **web:** 让 TanStack 路由开发工具与路由核心版本对齐 ([#8320](https://github.com/jjdufu/kt-api/issues/8320)) ([68f1595](https://github.com/jjdufu/kt-api/commit/68f1595abcc4a0e37d7191dd079bad4fdd08a309))
* **web:** 风险确认框在输入法组字结束和失焦时同步确认文本 ([5c6be3d](https://github.com/jjdufu/kt-api/commit/5c6be3d8cc597fdab9191d4551a3ac1689e5bf85))
* 升级 moego 到 v0.1.0-alpha.3，修复无 AVX 的 x86-64 CPU 上的 SIGILL 崩溃 ([#8322](https://github.com/jjdufu/kt-api/issues/8322)) ([e93a87b](https://github.com/jjdufu/kt-api/commit/e93a87bd2bad131a63219a058e41f66663eb044d)), closes [#8314](https://github.com/jjdufu/kt-api/issues/8314)


### Performance Improvements

* **password:** 改进密码校验与反馈 ([#6928](https://github.com/jjdufu/kt-api/issues/6928)) ([dff6500](https://github.com/jjdufu/kt-api/commit/dff6500eef8ef87788f5a2514164dc7a6060fdc9))
* 升级 MoeForge moejs/moego，请求体按需流式读取 ([#8311](https://github.com/jjdufu/kt-api/issues/8311)) ([af2a2de](https://github.com/jjdufu/kt-api/commit/af2a2de34997fb9b61bf92cbbece8151d8ad0b15))

## [0.0.25](https://github.com/jjdufu/kt-api/compare/v0.0.24...v0.0.25) (2026-11-12)


### Features

* **payment:** 易支付支持 RSA 签名方式 ([#8291](https://github.com/jjdufu/kt-api/issues/8291)) ([fd414d7](https://github.com/jjdufu/kt-api/commit/fd414d77ab9a51d41ae28b358a4123ab1417e2ea))


### Bug Fixes

* **channels:** 切换渠道时重置模型重定向同步状态 ([#8304](https://github.com/jjdufu/kt-api/issues/8304)) ([bb2420f](https://github.com/jjdufu/kt-api/commit/bb2420fa02a8be2ead38a5921dc97ac155dc81ae))

## [0.0.24](https://github.com/jjdufu/kt-api/compare/v0.0.23...v0.0.24) (2026-11-11)


### Features

* **channels:** 高级自定义渠道增加 DeepSeek 搜索与抓取路径选项 ([#8250](https://github.com/jjdufu/kt-api/issues/8250)) ([bace2ab](https://github.com/jjdufu/kt-api/commit/bace2ab76c135e421a1539f9a2ae1b7932c33828))
* **deepseek:** 补全 Responses 工具历史缺失的 reasoning ([#8162](https://github.com/jjdufu/kt-api/issues/8162)) ([267cb25](https://github.com/jjdufu/kt-api/commit/267cb256cbd755dba5eb9d43aa32279a4ff93d6f))
* **plugins:** 新增 gemini omni 1.2 flash 并把所有输入图片发送给 Vertex ([#8228](https://github.com/jjdufu/kt-api/issues/8228)) ([37c62f3](https://github.com/jjdufu/kt-api/commit/37c62f31c7717c22b6be338e49c82936829a0777))
* 支持用 HOST 环境变量设置监听地址 ([#8269](https://github.com/jjdufu/kt-api/issues/8269)) ([5793286](https://github.com/jjdufu/kt-api/commit/5793286e05d9b91f0b6247f5bd70b83fca0581c8))


### Bug Fixes

* **channel:** 所有 key 失效后重新启用某个 key 时恢复多 key 渠道 ([57a0eb8](https://github.com/jjdufu/kt-api/commit/57a0eb887b91e5c0b1938a2211c6684ac391fc8b))
* **channel:** 请求失败时保留手动禁用的渠道状态 ([e5604c3](https://github.com/jjdufu/kt-api/commit/e5604c3b341633a3734e1db6db2eecb2c674bd4b))
* **deepseek:** Chat Completions 中把 developer 角色映射为 system ([#8287](https://github.com/jjdufu/kt-api/issues/8287)) ([4951179](https://github.com/jjdufu/kt-api/commit/4951179fc142a593e22b077173b41b7b8908b97e))
* **oauth:** 创建 OAuth 用户时保存邀请人 ([#8247](https://github.com/jjdufu/kt-api/issues/8247)) ([cd9a341](https://github.com/jjdufu/kt-api/commit/cd9a3410d1d4034496408f6d23147ef712b61858))
* **sqlite:** SQLITE_PATH 为普通路径时保留默认 SQLite 参数 ([b29d339](https://github.com/jjdufu/kt-api/commit/b29d33931f36299fd635682d15b72877067532a8))
* **theme:** 认证页内联链接改用主题 link 色并避免专名断行 ([a080a77](https://github.com/jjdufu/kt-api/commit/a080a77fa9daa535a69edfaaace4894f5243e94b))
* **web:** 登录与注册页的法律条款文案支持翻译 ([#8254](https://github.com/jjdufu/kt-api/issues/8254)) ([2fe9917](https://github.com/jjdufu/kt-api/commit/2fe991770146f30c396d454ac6bf69d8447631cb))

## [0.0.23](https://github.com/jjdufu/kt-api/compare/v0.0.22...v0.0.23) (2026-11-07)


### Features

* 为 gpt-image-2.6 转发图像复杂度和标记参数 ([3dd6d88](https://github.com/jjdufu/kt-api/commit/3dd6d88bbdc43141564aeb1b8dca36d229a2acf8))


### Bug Fixes

* **auth:** 校验并修复 Redis 鉴权缓存完整性 ([a450257](https://github.com/jjdufu/kt-api/commit/a450257fc1d332b611f8fca4536dcb7908dc7333))
* **cache:** 修复用户和令牌鉴权缓存的 Redis 跨槽错误 ([755b351](https://github.com/jjdufu/kt-api/commit/755b351aaa851ae082855a65feae1153a159c139))
* **plugins:** 将上传插件同时挂载到顶层 /v1 等路径 ([4fbba52](https://github.com/jjdufu/kt-api/commit/4fbba52530b8eff86569e81f1014038b17539a40))
* **pricing:** 保存前逐项核对模型价格变更 ([8dea25a](https://github.com/jjdufu/kt-api/commit/8dea25a48cc9dea21f5e78eace96342d3604f173))
* **pricing:** 引导用户排查模型定价问题 ([4812ed5](https://github.com/jjdufu/kt-api/commit/4812ed5646e394d7b8ee2940728f91c4d9bff5fe))
* **theme:** 统一未保存价格状态的语义配色并遵循主题设置 ([5ed72b7](https://github.com/jjdufu/kt-api/commit/5ed72b73a5ac0215104e4edd2308c88ea4ffd02f))
* **vertex:** 按有效期缓存服务账号访问令牌 ([98cae58](https://github.com/jjdufu/kt-api/commit/98cae587606a3752fe3bd8d0d5cd89bbd2b592a0))
* 同步上游九项改进并适配开天主题与定价确认 ([b492165](https://github.com/jjdufu/kt-api/commit/b49216541b482ef583737ad520a649cdf0b69fa6))
* 明确会话缓存操作语义并支持按规则清理 ([c4868cc](https://github.com/jjdufu/kt-api/commit/c4868cc69737f25bc477d535774ece4e984a1fe4))

## [0.0.22](https://github.com/jjdufu/kt-api/compare/v0.0.21...v0.0.22) (2026-11-04)


### Features

* **channel:** 创建渠道时返回新 ID 及其与输入的对应关系 ([#8164](https://github.com/jjdufu/kt-api/issues/8164)) ([6960f9b](https://github.com/jjdufu/kt-api/commit/6960f9b1685b0c3b1ddc155a31a8d9109fcfbfbb))
* **gemini:** 新增 Argon 字段与推理参数映射 ([#8177](https://github.com/jjdufu/kt-api/issues/8177)) ([254f218](https://github.com/jjdufu/kt-api/commit/254f21866499c871abc7b67826fa2d4db6fac085))
* **plugins:** Gemini Omni 按 Vertex 返回的 token 计费 ([#8153](https://github.com/jjdufu/kt-api/issues/8153)) ([fe112e4](https://github.com/jjdufu/kt-api/commit/fe112e4c62ecdb2193704c394afbaf9749dee933))
* **plugins:** Vertex AI 渠道支持用 Gemini Omni 生成视频 ([#8142](https://github.com/jjdufu/kt-api/issues/8142)) ([eff4e1a](https://github.com/jjdufu/kt-api/commit/eff4e1a2c1de4e3b4b4ebe1c64ffe9887557f10a))
* **plugins:** 任务插件挂在厂商官方路径上并按厂商格式应答 ([#8117](https://github.com/jjdufu/kt-api/issues/8117)) ([ee3fe8a](https://github.com/jjdufu/kt-api/commit/ee3fe8a3702c307430f0a7db7b9884eff5ff16b4))
* **plugins:** 提示插件无法计费的任务模型 ([6ff33c4](https://github.com/jjdufu/kt-api/commit/6ff33c41f744e989368ab271367bb4a0867d6c8f))
* **relay:** 新增可选的 HTTP/2 健康探测 ([#8059](https://github.com/jjdufu/kt-api/issues/8059)) ([424d9d2](https://github.com/jjdufu/kt-api/commit/424d9d2a3bc9bd3557ab8673c19a89b40276fd34))
* **vertex:** 新增按渠道切换 v1beta1 端点的开关 ([#8179](https://github.com/jjdufu/kt-api/issues/8179)) ([0ab877d](https://github.com/jjdufu/kt-api/commit/0ab877d7864795575881d8cf15cadbbf73f00759))
* 模型性能统计纳入立即成功的任务 ([#8067](https://github.com/jjdufu/kt-api/issues/8067)) ([9dc7184](https://github.com/jjdufu/kt-api/commit/9dc7184d2da248efe25ca3085731e5c5ce4cc146))


### Bug Fixes

* **aws:** Bedrock Invoke 请求保留安全防护字段 ([#8071](https://github.com/jjdufu/kt-api/issues/8071)) ([82a10ba](https://github.com/jjdufu/kt-api/commit/82a10bafd1fdc826bc27c2a5619f8191920378c7))
* **billing:** 计费 prompt_tokens_details 中上报的 cache_creation_input_tokens ([#7909](https://github.com/jjdufu/kt-api/issues/7909)) ([e0f1699](https://github.com/jjdufu/kt-api/commit/e0f1699e4d2de108d76cad6e87f2f637c5f493d0))
* **cloudflare:** 保留 embedding 响应数据 ([#8041](https://github.com/jjdufu/kt-api/issues/8041)) ([ad13c5b](https://github.com/jjdufu/kt-api/commit/ad13c5b99324298d4f1c884b89bb07dece38f5af))
* **deps:** 升级 DOMPurify 到 3.4.17 ([#8116](https://github.com/jjdufu/kt-api/issues/8116)) ([eb5f457](https://github.com/jjdufu/kt-api/commit/eb5f4579a244791eb46d79f8d2c46acf393e81c0))
* **gemini:** chat 格式转换时保留顶层 imageConfig ([71aaec6](https://github.com/jjdufu/kt-api/commit/71aaec6ff74e19b4e4e8755b0b8fb44aa9737553))
* **gemini:** embedding 按上游 usageMetadata 计费 ([#8182](https://github.com/jjdufu/kt-api/issues/8182)) ([773e900](https://github.com/jjdufu/kt-api/commit/773e90055222b0cae1c9690d371cb76c21958f82))
* **logger:** 日志轮转后 gin 访问日志与 panic 恢复日志仍写入当前日志文件 ([#8098](https://github.com/jjdufu/kt-api/issues/8098)) ([222d261](https://github.com/jjdufu/kt-api/commit/222d26178c29e71b0ec4d01098b12ba100327bed))
* **plugins:** 加载自行声明 /{key} 地址的插件 ([#8119](https://github.com/jjdufu/kt-api/issues/8119)) ([7d7e9f2](https://github.com/jjdufu/kt-api/commit/7d7e9f2faa18480af25dd6ccd9bfa6a15da9641a))
* **plugins:** 可灵 4.0 时长限制在范围内并映射所有视频尺寸 ([#8118](https://github.com/jjdufu/kt-api/issues/8118)) ([33cb91f](https://github.com/jjdufu/kt-api/commit/33cb91fec1a83eaaf8e3209124f265f419e0c8c8))
* **plugins:** 可灵 4.0 现金计费优先使用可灵返回的 list_price ([#8125](https://github.com/jjdufu/kt-api/issues/8125)) ([e969c7f](https://github.com/jjdufu/kt-api/commit/e969c7f3fba7adee68a66686df34140cb6a47e82))
* **plugins:** 预扣或任务写入失败时仍对已转发的流计费 ([#8121](https://github.com/jjdufu/kt-api/issues/8121)) ([a14d8f9](https://github.com/jjdufu/kt-api/commit/a14d8f9964d748eb2486e8778696bc8db93234a9))
* **pricing:** 正确归类按请求动态计费的模型 ([#8010](https://github.com/jjdufu/kt-api/issues/8010)) ([97dc471](https://github.com/jjdufu/kt-api/commit/97dc4717627e5e6aca0cf05e5a119985888ff0ca))
* **profile:** 个人资料页遵循全局侧边栏显示设置 ([#7429](https://github.com/jjdufu/kt-api/issues/7429)) ([92b05f0](https://github.com/jjdufu/kt-api/commit/92b05f0950eb8bf2fbff094ab294aa37f53b93ea))
* **relay:** gpt-6.1-sol 与 gpt-6.1-terra 也应用 GPT-6 的 chat 参数规则 ([#8064](https://github.com/jjdufu/kt-api/issues/8064)) ([c1450bc](https://github.com/jjdufu/kt-api/commit/c1450bc5110abf2cb8004b334881c120bce7320d))
* **relaykit:** Claude 响应中保留工具参数里的数字 ([#7996](https://github.com/jjdufu/kt-api/issues/7996)) ([bc0a7c6](https://github.com/jjdufu/kt-api/commit/bc0a7c6dcd8c2acd7ca16c45c329c57cb6fa4c6a))
* **relaykit:** 保留与工具调用同时返回的 Gemini 文本 ([#7998](https://github.com/jjdufu/kt-api/issues/7998)) ([d3a307c](https://github.com/jjdufu/kt-api/commit/d3a307c5728c4be67f185d24caf97a3162f7dc92))
* **relaykit:** 修复 stop 既非字符串也非字符串数组时的协议转换问题 ([#7935](https://github.com/jjdufu/kt-api/issues/7935)) ([b5473d1](https://github.com/jjdufu/kt-api/commit/b5473d15eda4a340a9fad69abef5cfdd406df0c2))
* **relay:** 仅在遇到精确的裸 [DONE] 标记时结束流 ([#8074](https://github.com/jjdufu/kt-api/issues/8074)) ([24f3689](https://github.com/jjdufu/kt-api/commit/24f368973af1c16c7f0fefeaeb1efdc7a769fae0))
* **relay:** 允许 Azure 渠道开启 Responses WebSocket ([#8047](https://github.com/jjdufu/kt-api/issues/8047)) ([#8075](https://github.com/jjdufu/kt-api/issues/8075)) ([573c02a](https://github.com/jjdufu/kt-api/commit/573c02aa897ca5698a3a71b766c9c7e06285ccc8))
* **security:** 修复日志脱敏处理 URL 尾随标点的平方级开销 ([6677e01](https://github.com/jjdufu/kt-api/commit/6677e0109adfccc2055a88b19ed55904107715fe))
* **security:** 升级 @visactor/vchart 与 @visactor/react-vchart 到 2.1.7 ([4a98878](https://github.com/jjdufu/kt-api/commit/4a988782c5439101c2518cc22e84757ce26bfda3))
* **security:** 限制 zstd 解压窗口与请求体大小 ([700d94f](https://github.com/jjdufu/kt-api/commit/700d94fe0599e1261e37f172abc5d170533218a2))
* **task:** 任务超时前最多等待 72 小时 ([a4873cb](https://github.com/jjdufu/kt-api/commit/a4873cbfc099c8124f187d1adec4a5ba220b4370))
* **twofa:** 锁定到期后重新开始失败计数 ([#8172](https://github.com/jjdufu/kt-api/issues/8172)) ([cdfe6c5](https://github.com/jjdufu/kt-api/commit/cdfe6c546a7f61d10e1eb9f8fcc30ccb1be442b2))
* **xai:** 流式用量转换时保留 token 明细 ([#6420](https://github.com/jjdufu/kt-api/issues/6420)) ([4670297](https://github.com/jjdufu/kt-api/commit/4670297f75ca9be6019ac6a0bbe7467f712828dd))
* 上下文取消后仍统计已完成的非流式转发 ([#7844](https://github.com/jjdufu/kt-api/issues/7844)) ([60e8d1c](https://github.com/jjdufu/kt-api/commit/60e8d1c8c7a2f5a55f38e1ad79a3729204b7d495))
* 亲和渠道回退从最高优先级开始 ([#8078](https://github.com/jjdufu/kt-api/issues/8078)) ([b6df924](https://github.com/jjdufu/kt-api/commit/b6df9244f7238b2dc0a16fd3119dae23c0c023e1))
* 先保存 Turnstile 密钥再允许启用 ([#7960](https://github.com/jjdufu/kt-api/issues/7960)) ([0190632](https://github.com/jjdufu/kt-api/commit/0190632950fcc77aac1b2617c61c1e97a9025dc9))
* 退出登录时卸载已登录布局，停止无凭证的重复请求 ([#8110](https://github.com/jjdufu/kt-api/issues/8110)) ([f389819](https://github.com/jjdufu/kt-api/commit/f38981943c0291c8ad73448bb1a10ac39225b909))


### Performance Improvements

* **relay:** 参数覆盖中的正则不再每次请求都重新编译 ([#8061](https://github.com/jjdufu/kt-api/issues/8061)) ([14a2c9f](https://github.com/jjdufu/kt-api/commit/14a2c9ffec3c20929781f55fd627467e8cece9b1))
* 用 moego 读取和编辑请求 JSON 与 base64 ([#8148](https://github.com/jjdufu/kt-api/issues/8148)) ([d97a7e3](https://github.com/jjdufu/kt-api/commit/d97a7e37b99f35c22206f9cc74e1a5398596bbb8))

## [0.0.21](https://github.com/jjdufu/kt-api/compare/v0.0.20...v0.0.21) (2026-10-24)


### Bug Fixes

* **logging:** 访问日志中隐藏查询参数里的凭据 ([#7972](https://github.com/jjdufu/kt-api/issues/7972)) ([63bd564](https://github.com/jjdufu/kt-api/commit/63bd564c3a55a7432fb170c887fc015eefa5032b))
* **web:** 切换编辑抽屉记录时不再残留上一条的表单值 ([#7989](https://github.com/jjdufu/kt-api/issues/7989)) ([c54c049](https://github.com/jjdufu/kt-api/commit/c54c049ecdb4c08bbdf3fcf8a79c5ec259c8d221))
* 同步上游 new-api 两个修复（访问日志脱敏、编辑抽屉串值） ([7c4164f](https://github.com/jjdufu/kt-api/commit/7c4164f248403dad3e029ece215956d2864d0706))

## [0.0.20](https://github.com/jjdufu/kt-api/compare/v0.0.19...v0.0.20) (2026-10-23)


### Features

* **theme:** 开天漫画主题下禁用字体选项并提示 ([9190210](https://github.com/jjdufu/kt-api/commit/9190210dedd44f7033a806cb78d2855cbc404920))


### Bug Fixes

* **theme:** 开天漫画主题下圆角/密度设置生效，字体选项置灰 ([063bd52](https://github.com/jjdufu/kt-api/commit/063bd52815b1acfd53f8ff187636471f7f6990ea))
* **theme:** 开天漫画主题下圆角与密度设置生效 ([808d707](https://github.com/jjdufu/kt-api/commit/808d707063f1d318239dbf14eae71da5984c2da6))

## [0.0.19](https://github.com/jjdufu/kt-api/compare/v0.0.18...v0.0.19) (2026-10-23)


### Features

* 文档页外壳复用 marketing 组件 + Toast 关闭按钮 token 化 ([f67631f](https://github.com/jjdufu/kt-api/commit/f67631fba6b4062704a894e933b40a1663f186b9))

## [0.0.18](https://github.com/jjdufu/kt-api/compare/v0.0.17...v0.0.18) (2026-10-22)


### Features

* **theme:** 语义 token 层与 ui-bridge，统一下拉菜单样式 ([a5506a9](https://github.com/jjdufu/kt-api/commit/a5506a9a317387573cabd25d22d3588ace9a2cb3))

## [0.0.17](https://github.com/jjdufu/kt-api/compare/v0.0.16...v0.0.17) (2026-10-22)


### Features

* **billing:** OpenAI 12 小时提示缓存写入按独立价格计费 ([#7965](https://github.com/jjdufu/kt-api/issues/7965)) ([9f4eb8b](https://github.com/jjdufu/kt-api/commit/9f4eb8bd945d094a02c3cff1f5427df40f3b5a52))
* **email:** 新增 Resend 邮件服务商 ([#7880](https://github.com/jjdufu/kt-api/issues/7880)) ([f2214e2](https://github.com/jjdufu/kt-api/commit/f2214e2a4dae313376144c9b22560216a2f86275))
* **pricing:** 按站点汇率调整同步来的上游价格 ([e19e340](https://github.com/jjdufu/kt-api/commit/e19e3400d858107b87b8c619d33287d099a896c6))
* **task:** 原生插件路由接受 multipart 请求体 ([c260ae8](https://github.com/jjdufu/kt-api/commit/c260ae89674dbedacfb8c95c6db0c254c39f4d72))
* **task:** 向任务插件驱动传递客户端请求头 ([bc9fb0b](https://github.com/jjdufu/kt-api/commit/bc9fb0b6456ae63e6cfa9e7b9e59b014c55e7924))
* **task:** 普通渠道可在共享插件端点上参与竞争 ([0b77d79](https://github.com/jjdufu/kt-api/commit/0b77d79fa2a32538a484fba692eda2665bca9d70))
* **web:** 可从使用日志详情复制模型名 ([392b00e](https://github.com/jjdufu/kt-api/commit/392b00e510e6a0fbb053da1f5b79b6e9deaee9b3))
* **web:** 同步上游 0017 后的页面主题适配（默认 / 开天漫画） ([3294292](https://github.com/jjdufu/kt-api/commit/32942925b07a43601d9e21df9c5e2b42f0210b1f))


### Bug Fixes

* **billing:** 对未拆分 5m/1h 的 Claude 缓存写入计费 ([d3753e2](https://github.com/jjdufu/kt-api/commit/d3753e24328eae489fc7d3747f6685069c8f4876))
* **channels:** 保留高级自定义渠道的请求体透传设置 ([#7971](https://github.com/jjdufu/kt-api/issues/7971)) ([29c987f](https://github.com/jjdufu/kt-api/commit/29c987f5258136e93f65111348337a93606f4a4c))
* **relay:** Responses 流已送达时正常结束，不再误报断连错误 ([#7956](https://github.com/jjdufu/kt-api/issues/7956)) ([d9db1dd](https://github.com/jjdufu/kt-api/commit/d9db1dd1aba9840d184f8521405207129f422029))
* **relay:** 保持客户端 JSON Schema 的属性顺序 ([22180a3](https://github.com/jjdufu/kt-api/commit/22180a3669290dc1104a6bcd5b40d951736212eb))
* **relay:** 大的流式事件不再截断慢速客户端 ([5c9d51c](https://github.com/jjdufu/kt-api/commit/5c9d51c6d0996d5da92576ea58dad6fc7258a843))
* **task:** 由任务插件自行校验请求 ([7ee9f91](https://github.com/jjdufu/kt-api/commit/7ee9f9108f6ca5e61c4d8e48614978414b3016bc))
* 同步上游 new-api 0017（Resend 完整合入 + 16 个上游提交），适配两套主题页面 ([d271932](https://github.com/jjdufu/kt-api/commit/d271932d5009079a67ed2319598a9aea64da3361))
* 将 Go 升级到 1.26.10 以修复 CVE-2026-111943 ([#7942](https://github.com/jjdufu/kt-api/issues/7942)) ([3949c10](https://github.com/jjdufu/kt-api/commit/3949c107b1831125b6e5c44b10cc20056714a691))

## [0.0.16](https://github.com/jjdufu/kt-api/compare/v0.0.15...v0.0.16) (2026-10-20)


### Features

* **dashboard:** 在总 token 旁显示缓存用量 ([#7773](https://github.com/jjdufu/kt-api/issues/7773)) ([e07b5a0](https://github.com/jjdufu/kt-api/commit/e07b5a00e88f582ef4cb8cac1dddb719354674cc))
* 支持阿里多模态向量化模型 qwen3-vl-embedding ([#5179](https://github.com/jjdufu/kt-api/issues/5179)) ([39f43a6](https://github.com/jjdufu/kt-api/commit/39f43a63a19ac5d1e02118eb652f03fb82f46d94))


### Bug Fixes

* DeepSeek 美元钱包为零时回退到人民币余额 ([#7917](https://github.com/jjdufu/kt-api/issues/7917)) ([881610b](https://github.com/jjdufu/kt-api/commit/881610b4627346f8a65f400f1ca0349d4e819d92))
* **kling:** 插件升级到 1.1.1 ([8010cfd](https://github.com/jjdufu/kt-api/commit/8010cfd956c83d5f95554b8eb63bc4e1d3cb13ef))
* **kling:** 支持单个 API Key ([#7897](https://github.com/jjdufu/kt-api/issues/7897)) ([9bc29fb](https://github.com/jjdufu/kt-api/commit/9bc29fbd265f3d0615fa69189e015f226fbdbbcb))
* **limiter:** Redis 清空后恢复限流脚本 ([#6486](https://github.com/jjdufu/kt-api/issues/6486)) ([bc3f465](https://github.com/jjdufu/kt-api/commit/bc3f4655351b5c185af389c0898f41b23f5616e6))
* **relay:** Claude 流式请求在准备和重试期间持续保活 ([#7857](https://github.com/jjdufu/kt-api/issues/7857)) ([797ce9c](https://github.com/jjdufu/kt-api/commit/797ce9cc5dda7888341a0d96c9d68172b9bd46fc))
* **relaykit:** 为 Claude 合并相邻助手消息时保留工具调用 ([#7921](https://github.com/jjdufu/kt-api/issues/7921)) ([b311278](https://github.com/jjdufu/kt-api/commit/b31127896e6956dae001d268185d1a70b4a4802f))
* **task:** 修复任务提交与轮询的请求头覆盖 ([#7918](https://github.com/jjdufu/kt-api/issues/7918)) ([f31c966](https://github.com/jjdufu/kt-api/commit/f31c96664b0c5bf2dd8a1e76bb765d96677f3325))
* **task:** 查询重定向时仅向允许的主机发送凭据 ([c48c735](https://github.com/jjdufu/kt-api/commit/c48c7351accb90e73cb5bac5ff358dec086cf2d7))
* **task:** 每次重试重新计价，并在提交前预留额度 ([90f6c5c](https://github.com/jjdufu/kt-api/commit/90f6c5cca0431a0095afb9d4ebd851242e6093d5))
* 同步上游 new-api 13 个修复与功能（不含 Resend），适配缓存用量主题样式 ([56d3dbc](https://github.com/jjdufu/kt-api/commit/56d3dbc70ea5c9f91de0e2c1508c266f64df6571))

## [0.0.15](https://github.com/jjdufu/kt-api/compare/v0.0.14...v0.0.15) (2026-10-20)


### Features

* **home:** 首页、关于、文档改为网格底面 + 首屏赛博层 ([37fe000](https://github.com/jjdufu/kt-api/commit/37fe0003797fe8bd93320ef5bf5df4aa11ef4e4d))
* **i18n:** 首页漫画腔文案改为中性专业表述（7 种语言） ([4af5bb6](https://github.com/jjdufu/kt-api/commit/4af5bb6824162084708e9f3b776c315242f53982))
* **theme:** 删除简易主题，只保留默认与开天漫画 ([4b5ac97](https://github.com/jjdufu/kt-api/commit/4b5ac97330b5898e80f538316694793aa6f15327))
* **theme:** 开天漫画全站统一使用控制台字体 ([90123a0](https://github.com/jjdufu/kt-api/commit/90123a0621525abe80f95e2b1559b6f6a874aa57))
* **toast:** 提示移到右下角，成功提示 2 秒自动消失 ([7afdb74](https://github.com/jjdufu/kt-api/commit/7afdb748a2c71be734a0088788e7e5627f3bba63))
* 开天漫画统一字体、删除简易主题、首页背景重构与提示调整 ([a08c4e7](https://github.com/jjdufu/kt-api/commit/a08c4e78679351e1e763025b4ae9950247669b41))

## [0.0.14](https://github.com/jjdufu/kt-api/compare/v0.0.13...v0.0.14) (2026-10-20)


### Features

* **home:** 默认与简易主题的首页、关于页改为企业级 SaaS 布局 ([ce6585c](https://github.com/jjdufu/kt-api/commit/ce6585c8db65b84bcb726be598635e697ad235ca))
* **layout:** 控制台入口仅登录后显示，头像菜单新增控制台，控制台顶栏三栏布局 ([9c343fa](https://github.com/jjdufu/kt-api/commit/9c343fa39e555275884e77460f3e0a4bb14ec04b))
* **theme:** 开天漫画控制台改用 Chakra Petch + 系统字体，漫画字体仅用于首页/关于/登录 ([1318b54](https://github.com/jjdufu/kt-api/commit/1318b545deafead93d313bbe6cc95a0c7167fed4))
* **theme:** 恢复默认主题替代暗夜，超大字体简易改为简易 + 独立大字体开关 ([c77ae00](https://github.com/jjdufu/kt-api/commit/c77ae000c8841212e0c3dac2c4b34206e9213d11))
* 主题重整（默认 / 开天漫画 / 简易 + 大字体开关）与企业级首页 ([dede5a7](https://github.com/jjdufu/kt-api/commit/dede5a78aa0c4fb8ff65779ecadd848085f8e67c))


### Bug Fixes

* **home:** 首页与关于页各区块不再使用 Reveal 入场动画，数据区移除外层卡片 ([2256ea5](https://github.com/jjdufu/kt-api/commit/2256ea58c76b5795157d05cb3f3c3b9cc3c479a0))
* **layout:** 控制台顶栏导航不换行，居中搜索框按断点收窄 ([756d9af](https://github.com/jjdufu/kt-api/commit/756d9af982632968f4ff2ed0a47b6e5cefdf1d96))

## [0.0.13](https://github.com/jjdufu/kt-api/compare/v0.0.12...v0.0.13) (2026-10-20)


### Features

* **auth:** 登录页移除立绘，改为全屏赛博朋克场景 ([a2f3b45](https://github.com/jjdufu/kt-api/commit/a2f3b451bf76b8d294d0e2b35b73eef94e0d3206))
* **home:** 首页与关于页使用一张固定连续的页面背景 ([c42881d](https://github.com/jjdufu/kt-api/commit/c42881dfb109ad3eef5932e5e69081e62bc35133))
* **layout:** 统一 SiteHeader，控制台与公共页共用同一顶栏 ([b72a1a4](https://github.com/jjdufu/kt-api/commit/b72a1a42179c89cae0c426c6da4f596eecb6a469))
* 统一顶栏、连续页面背景、登录页场景与表格空状态居中 ([55bc4b6](https://github.com/jjdufu/kt-api/commit/55bc4b6c546f13b5e1b8a22dc8e62fbb42f9e92c))


### Bug Fixes

* **data-table:** 空状态改为表格外层非滚动容器中的绝对定位覆盖层 ([26e278c](https://github.com/jjdufu/kt-api/commit/26e278ceed87c0dd4bef21d8b79ad9b64fa3cb8d))

## [0.0.12](https://github.com/jjdufu/kt-api/compare/v0.0.11...v0.0.12) (2026-10-20)


### Features

* **home:** enterprise SaaS finish for home and about outside KT Comic ([fad6bf2](https://github.com/jjdufu/kt-api/commit/fad6bf25780e7f082435f28b4eeca2bc958a3ea8))
* **home:** one layout system for home and about ([be3a900](https://github.com/jjdufu/kt-api/commit/be3a900de7f886600e485129db2f91929f26d947))
* **layout:** full-width sticky public header on every public page ([93971eb](https://github.com/jjdufu/kt-api/commit/93971eb3a5ebcf45863c417460ed61ac26ab7681))


### Bug Fixes

* **auth:** one session-expired toast and a quiet sign-out ([d0f59b1](https://github.com/jjdufu/kt-api/commit/d0f59b135a12d4ecc3e40e70e5c0b5f5615835b7))
* **data-table:** centre the empty state in the visible table viewport ([6a11f14](https://github.com/jjdufu/kt-api/commit/6a11f1454a8ce3ec0f788c6699956c1a4b38ceea))

## [0.0.11](https://github.com/jjdufu/kt-api/compare/v0.0.10...v0.0.11) (2026-10-20)


### Features

* **brand:** monochrome currentColor logo outside KT Comic ([b1f15b8](https://github.com/jjdufu/kt-api/commit/b1f15b8d39310651b3d1c47c21678e4c34a636d2))
* **home:** clean theme-token variant of home, about, docs and auth pages ([d0f4195](https://github.com/jjdufu/kt-api/commit/d0f41955170afbd2fd6571123c9597be9a7ba719))
* **layout:** comic-styled public header navigation and icon buttons ([9db7b30](https://github.com/jjdufu/kt-api/commit/9db7b30b1cf181ff8395e68f0b7507f2003b5fe8))
* **theme:** full comic fonts for KT Comic via unicode-range slices ([f0fecb3](https://github.com/jjdufu/kt-api/commit/f0fecb3d89a78ce7e7a79ce99a0d62f8f0ffc003))
* **theme:** keep only underground, simple-large and kt-comic presets ([cebff1f](https://github.com/jjdufu/kt-api/commit/cebff1ff4edf4f2de7185a157f6f0c1588e4d339))
* **theme:** 三主题收敛、漫画全字体与页面跟随主题 ([abb272b](https://github.com/jjdufu/kt-api/commit/abb272b978f3aa79a7255146f8fc8f757edb016c))


### Bug Fixes

* **pricing:** single table outline and readable headers in model details ([53a07e7](https://github.com/jjdufu/kt-api/commit/53a07e7d729b3d040634b1c1ec127312003fa844))

## [0.0.10](https://github.com/jjdufu/kt-api/compare/v0.0.9...v0.0.10) (2026-10-20)


### Features

* **web:** add KT Comic (开天漫画) console theme preset ([9316775](https://github.com/jjdufu/kt-api/commit/93167754f95aacf340b78581c381b9479097d069))
* **web:** comic display fonts for console UI via unicode-range subsets ([36779e0](https://github.com/jjdufu/kt-api/commit/36779e06f80621812e60aab6cadcb5b36147da10))
* **web:** make KT Comic the default theme preset ([159c740](https://github.com/jjdufu/kt-api/commit/159c7401ac6effb7b66dc916117aa04a0e21200b))
* **web:** 控制台「开天漫画」主题预设（默认） ([cb9eafd](https://github.com/jjdufu/kt-api/commit/cb9eafd15a164299da1a6ec411259a3b59eca6c0))

## [0.0.9](https://github.com/jjdufu/kt-api/compare/v0.0.8...v0.0.9) (2026-10-20)


### Features

* **brand:** 开天大模型 / KTAPI logo and default site name ([a8d5fa9](https://github.com/jjdufu/kt-api/commit/a8d5fa91b23c1b7c42d57aad2108ab88e9cc4667))
* **web:** comic restyle for docs, about, auth pages and the user menu ([5188528](https://github.com/jjdufu/kt-api/commit/5188528ee24ed5811432d7185de07d45799f5833))
* 开天大模型品牌 + 全站漫画风格 + 前端性能优化 ([3d83264](https://github.com/jjdufu/kt-api/commit/3d83264c2b392b8d585eb4295d5860b4e714b03c))


### Bug Fixes

* **web:** seamless model marquee and sign-in first step on home page ([d16e248](https://github.com/jjdufu/kt-api/commit/d16e248a5458943d71b1c9babc6b9deb86b66fab))


### Performance Improvements

* **web:** lazy-load locales and slim the lobe icon registry ([de87e51](https://github.com/jjdufu/kt-api/commit/de87e51dc1e570db34bf6d279034d1a333c46e21))
* **web:** preload the home hero image and headline font ([965c8ac](https://github.com/jjdufu/kt-api/commit/965c8acb1aa9b069694a227a8f7b487b5a40fbfa))

## [0.0.8](https://github.com/jjdufu/kt-api/compare/v0.0.7...v0.0.8) (2026-10-20)


### Features

* **web:** comic cyberpunk home page ([44a1fad](https://github.com/jjdufu/kt-api/commit/44a1fad142c3223639b61bf0b1a20560705276fa))
* **web:** comic cyberpunk home page ([d419732](https://github.com/jjdufu/kt-api/commit/d419732af333e163f952b6f4b0aa2443900b259c))

## [0.0.7](https://github.com/jjdufu/kt-api/compare/v0.0.6...v0.0.7) (2026-10-19)


### Features

* require sign-in for the model square and announcements, remove rankings ([0675743](https://github.com/jjdufu/kt-api/commit/0675743ecb33414ebbf591d38893eb4e8989192f))
* **web:** follow the browser language and remove the language switcher ([c1551fd](https://github.com/jjdufu/kt-api/commit/c1551fd2bb2c05d20024a29090f838b2bb75bc0f))


### Bug Fixes

* **asset:** ListAssets 越权修复；模型广场/公告登录可见；删除排行榜；语言跟随浏览器 ([b0dc7f5](https://github.com/jjdufu/kt-api/commit/b0dc7f5549e65bcbd53c3386987cc6e7a53d0df2))
* **asset:** verify every ListAssets group id belongs to the caller ([32e6fbf](https://github.com/jjdufu/kt-api/commit/32e6fbf648d607683c229aa14cd1a91fac88156f))

## [0.0.6](https://github.com/jjdufu/kt-api/compare/v0.0.5...v0.0.6) (2026-10-19)


### Features

* **web:** add API docs pages ([7ffcf60](https://github.com/jjdufu/kt-api/commit/7ffcf6092ebffa4c882eec3cf4001f963a341f27))
* **web:** add API docs pages ([2956fc3](https://github.com/jjdufu/kt-api/commit/2956fc3af0e8c6ca68d6af4bd65b0ebdff560a77))

## [0.0.5](https://github.com/jjdufu/kt-api/compare/v0.0.4...v0.0.5) (2026-10-19)


### Features

* **channel:** read Seedance channel balance from New API compatible suppliers ([39d8ed6](https://github.com/jjdufu/kt-api/commit/39d8ed6e6eb928b014ffccfa9e9b0cb8fa373404))


### Bug Fixes

* **billing:** log task pre-deducts as pending settlement and stop assuming US dollars ([69875bc](https://github.com/jjdufu/kt-api/commit/69875bcaa22422e66358185c53c9439fa1353022))
* **seedance:** render a queued body before the first poll and send a queued callback on submit ([05b417b](https://github.com/jjdufu/kt-api/commit/05b417bd2e617b3b81239e96a91389b6fc87240a))
* **seedance:** 提交即返回 queued 并发送 queued 回调；任务预扣日志改为待结算；豆包视频渠道余额 ([247905a](https://github.com/jjdufu/kt-api/commit/247905a8fd8f6fdc9477a1ee59235cd78abe6052))

## [0.0.4](https://github.com/jjdufu/kt-api/compare/v0.0.3...v0.0.4) (2026-10-19)


### Features

* **web:** remove the upstream update checker and "update available" badge ([ab58cb4](https://github.com/jjdufu/kt-api/commit/ab58cb41344c00da16d3c630a31527038bf1a1de))


### Bug Fixes

* **relay:** stop sending upstream attribution headers to OpenRouter ([a8045a6](https://github.com/jjdufu/kt-api/commit/a8045a633ca7e62912b7242b35f940e84b0f6e80))
* **server:** keep the "panic detected" token in panic logs for alerting ([eff88c4](https://github.com/jjdufu/kt-api/commit/eff88c4e7fb62d152e5ad37c6781c0ebbfc3ebdf))
* **server:** log panics server-side and return a generic 500 ([929c333](https://github.com/jjdufu/kt-api/commit/929c3330c1be8f6f4399aa5b00a406ca726fb6c7))

## [0.0.3](https://github.com/jjdufu/kt-api/compare/v0.0.2...v0.0.3) (2026-10-19)


### Features

* **monitor:** add task callback metrics and alerts (step 16) ([c5b8eb4](https://github.com/jjdufu/kt-api/commit/c5b8eb453a49a7a2e66555fad27a5d13daaedeb6))
* Seedance task callbacks (callback_url) ([8884f22](https://github.com/jjdufu/kt-api/commit/8884f22667faa27168318d7ccc47a53d59a38d3e))
* **seedance:** accept callback_url on video task submit ([6b2dbb7](https://github.com/jjdufu/kt-api/commit/6b2dbb75b842abd0fb7c7e9cfbc6980afa4ed605))
* **task:** add optional HMAC signing for task callbacks ([798a9bd](https://github.com/jjdufu/kt-api/commit/798a9bd1283cdd787c61a329d1b44c360fffc67b))
* **task:** add task callback settings ([64e566e](https://github.com/jjdufu/kt-api/commit/64e566ea098fd75d3eb6651a2016e38fe1da3d6e))
* **task:** add task callback subscription and outbox models ([116dfab](https://github.com/jjdufu/kt-api/commit/116dfab1592b0c124725e63665b371a7b74ef9f5))
* **task:** add upstream callback fast path (step 13) ([9e43618](https://github.com/jjdufu/kt-api/commit/9e436188769a93621b1a35729ac6c9b62949e3c7))
* **task:** deliver task callbacks with retries and leases ([3500bda](https://github.com/jjdufu/kt-api/commit/3500bda43d734a873426b7edafd554203b3179fb))
* **task:** enqueue task callback events on status transitions ([9e6d316](https://github.com/jjdufu/kt-api/commit/9e6d3168c07e0fddc9aa804743ff0272f409c1f5))
* **task:** honor execution_expires_after for task timeout ([b62b551](https://github.com/jjdufu/kt-api/commit/b62b551b8d2a99748a338435ef2ad54fd4e62519))
* **task:** validate customer callback_url with SSRF protection ([5cc02f5](https://github.com/jjdufu/kt-api/commit/5cc02f57e4c1f22649cd655d4ec705c4ccd24759))
* **web:** show task callback deliveries and settings (step 15) ([d62acb5](https://github.com/jjdufu/kt-api/commit/d62acb556b3ff90bddbc54d49f494195ebd748c9))


### Bug Fixes

* **doubao:** treat supplier HTTP 400 failed-task body as failure ([6711efb](https://github.com/jjdufu/kt-api/commit/6711efb414bb0bc570ef4f237c14e7f1fb1789ed))
* **task:** keep task data consistent with locally decided terminal states ([dae9542](https://github.com/jjdufu/kt-api/commit/dae9542e78554a1631e8d2140bf0400038d03f9c))

## [0.0.2](https://github.com/jjdufu/kt-api/compare/v0.0.1...v0.0.2) (2026-10-19)


### Features

* Seedance asset relay and video path alias ([#10](https://github.com/jjdufu/kt-api/issues/10)) ([60f4dc5](https://github.com/jjdufu/kt-api/commit/60f4dc52ea63f1436441513adec9ef520f69916e))

## [0.0.1](https://github.com/jjdufu/kt-api/compare/v0.0.0...v0.0.1) (2026-10-19)


### Bug Fixes

* **ci:** skip duplicate test runs on release PRs and release merges ([b215bd2](https://github.com/jjdufu/kt-api/commit/b215bd201af7ca3dd086710a12a5083072472595))
* **ci:** skip duplicate test runs on release PRs and release merges ([1a3cbbc](https://github.com/jjdufu/kt-api/commit/1a3cbbccbb0821f571e054d66b18154389878d5b))

## 0.0.0 (2026-10-18)


### Features

* release pipeline with release-please and Docker Hub/ACR publish ([8e53c8f](https://github.com/jjdufu/kt-api/commit/8e53c8f5c197ce1ae294c7ebbefda16d9cd1d3a5))
* release pipeline with release-please and Docker Hub/ACR publish ([3481eb7](https://github.com/jjdufu/kt-api/commit/3481eb7b149f8d0aa755bb1a19075ef7e5262877))
