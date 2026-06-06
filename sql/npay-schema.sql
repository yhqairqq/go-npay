-- =============================================================================
-- npay 全量表结构（自动生成，勿手改；源文件见 sql/schema*.sql）
-- 生成: python3 scripts/generate-init-sql.py
-- =============================================================================

CREATE DATABASE IF NOT EXISTS `npay` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE `npay`;

-- ----- from schema.sql -----
-- 账套：一套独立核算主体，所有科目/凭证/账户均归属某账套
CREATE TABLE acct_book (
    id            BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    book_code     VARCHAR(32)  NOT NULL UNIQUE COMMENT '账套编码',
    book_name     VARCHAR(128) NOT NULL COMMENT '账套名称',
    currency      VARCHAR(8)   NOT NULL DEFAULT 'CNY' COMMENT '本位币代码',
    fiscal_year   INT          NOT NULL COMMENT '当前会计年度',
    status        VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT '状态：ACTIVE启用 INACTIVE停用',
    created_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间'
) COMMENT '账套：独立核算账簿，隔离科目/凭证/业务账户';

-- 会计科目：总账科目主数据，构成科目树；凭证分录必须引用末级科目
CREATE TABLE acct_subject (
    id            BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    book_id       BIGINT       NOT NULL COMMENT '所属账套ID',
    subject_code  VARCHAR(32)  NOT NULL COMMENT '科目编码（如 11222004，可对接 EBS）',
    subject_name  VARCHAR(128) NOT NULL COMMENT '科目名称',
    parent_id     BIGINT       DEFAULT 0 COMMENT '父科目ID，0表示顶级科目',
    subject_type  VARCHAR(16)  NOT NULL COMMENT '科目类型：ASSET资产 LIABILITY负债 EQUITY权益 COST成本 INCOME收入 EXPENSE费用',
    balance_dir   VARCHAR(8)   NOT NULL COMMENT '余额方向：DEBIT借方 CREDIT贷方',
    level_num     INT          NOT NULL DEFAULT 1 COMMENT '科目级次',
    is_leaf       VARCHAR(16)  NOT NULL DEFAULT 'LEAF' COMMENT '是否末级：LEAF末级 NON_LEAF非末级',
    aux_types     VARCHAR(256) DEFAULT NULL COMMENT '辅助核算类型编码，多个逗号分隔',
    status        VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT '状态：ACTIVE启用 INACTIVE停用',
    created_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE KEY uk_book_subject (book_id, subject_code),
    KEY idx_book_parent (book_id, parent_id)
) COMMENT '会计科目：总账科目树，记账方案最终落账到此表';

-- 辅助核算类型：扩展科目核算维度（部门/客户/项目等）
CREATE TABLE acct_auxiliary_type (
    id            BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    book_id       BIGINT       NOT NULL COMMENT '所属账套ID',
    type_code     VARCHAR(32)  NOT NULL COMMENT '辅助核算类型编码，如DEPT部门 CUSTOMER客户',
    type_name     VARCHAR(64)  NOT NULL COMMENT '辅助核算类型名称',
    status        VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT '状态：ACTIVE启用 INACTIVE停用',
    UNIQUE KEY uk_book_type (book_id, type_code)
) COMMENT '辅助核算类型：定义凭证可挂接的核算维度类别';

-- 辅助核算项：某类型下的具体值（如客户 A、部门 B）
CREATE TABLE acct_auxiliary_item (
    id            BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    book_id       BIGINT       NOT NULL COMMENT '所属账套ID',
    type_id       BIGINT       NOT NULL COMMENT '辅助核算类型ID',
    item_code     VARCHAR(64)  NOT NULL COMMENT '辅助核算项编码',
    item_name     VARCHAR(128) NOT NULL COMMENT '辅助核算项名称',
    status        VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT '状态：ACTIVE启用 INACTIVE停用',
    UNIQUE KEY uk_book_type_item (book_id, type_id, item_code)
) COMMENT '辅助核算项：辅助核算类型的具体取值';

-- 会计期间：控制某月是否允许录入/记账凭证
CREATE TABLE acct_period (
    id            BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    book_id       BIGINT       NOT NULL COMMENT '所属账套ID',
    period_year   INT          NOT NULL COMMENT '会计年度',
    period_month  INT          NOT NULL COMMENT '会计月份',
    start_date    DATE         NOT NULL COMMENT '期间开始日期',
    end_date      DATE         NOT NULL COMMENT '期间结束日期',
    status        VARCHAR(16)  NOT NULL DEFAULT 'OPEN' COMMENT '期间状态：OPEN未结账 CLOSED已结账',
    closed_at     DATETIME     DEFAULT NULL COMMENT '结账时间',
    UNIQUE KEY uk_book_period (book_id, period_year, period_month)
) COMMENT '会计期间：按月开账/关账，关账后禁止再记账';

-- ========== 会计中心：凭证 ==========

-- 凭证头：一张复式记账凭证，状态流转 草稿→提交→审核→记账
CREATE TABLE acct_voucher (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    book_id         BIGINT       NOT NULL COMMENT '所属账套ID',
    voucher_no      VARCHAR(32)  NOT NULL COMMENT '凭证号',
    voucher_date    DATE         NOT NULL COMMENT '凭证日期',
    period_year     INT          NOT NULL COMMENT '会计年度',
    period_month    INT          NOT NULL COMMENT '会计月份',
    voucher_type    VARCHAR(16)  NOT NULL DEFAULT 'GENERAL' COMMENT '凭证类型：GENERAL记账 RECEIPT收款 PAYMENT付款 TRANSFER转账',
    summary         VARCHAR(512) DEFAULT NULL COMMENT '凭证摘要',
    attachment_cnt  INT          NOT NULL DEFAULT 0 COMMENT '附件张数',
    total_debit     DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '借方合计金额',
    total_credit    DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '贷方合计金额',
    status          VARCHAR(16)  NOT NULL DEFAULT 'DRAFT' COMMENT '凭证状态：DRAFT草稿 SUBMITTED已提交 APPROVED已审核 POSTED已记账 VOID已作废',
    maker           VARCHAR(64)  DEFAULT NULL COMMENT '制单人',
    reviewer        VARCHAR(64)  DEFAULT NULL COMMENT '审核人',
    poster          VARCHAR(64)  DEFAULT NULL COMMENT '记账人',
    submitted_at    DATETIME     DEFAULT NULL COMMENT '提交时间',
    approved_at     DATETIME     DEFAULT NULL COMMENT '审核时间',
    posted_at       DATETIME     DEFAULT NULL COMMENT '记账时间',
    idempotent_key  VARCHAR(64)  DEFAULT NULL COMMENT '幂等键，防重复生成凭证（如 POST_BIZ_业务单号）',
    source_biz_no   VARCHAR(64)  DEFAULT NULL COMMENT '上游业务单号，关联 acc_customer_account_flow.biz_no',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE KEY uk_book_voucher_no (book_id, voucher_no),
    UNIQUE KEY uk_idempotent (book_id, idempotent_key),
    KEY idx_book_period_status (book_id, period_year, period_month, status)
) COMMENT '凭证头：复式记账凭证主表，借贷合计必须相等';

-- 凭证分录：凭证的每一行，指向 acct_subject 中的一个末级科目
CREATE TABLE acct_voucher_entry (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    voucher_id      BIGINT       NOT NULL COMMENT '凭证头ID',
    line_no         INT          NOT NULL COMMENT '分录行号',
    subject_id      BIGINT       NOT NULL COMMENT '会计科目ID，关联 acct_subject.id',
    subject_code    VARCHAR(32)  NOT NULL COMMENT '会计科目编码（冗余，便于查询）',
    summary         VARCHAR(256) DEFAULT NULL COMMENT '分录摘要',
    debit_amount    DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '借方金额',
    credit_amount   DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '贷方金额',
    aux_snapshot    JSON         DEFAULT NULL COMMENT '辅助核算快照JSON',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    KEY idx_voucher (voucher_id)
) COMMENT '凭证分录：凭证行明细，一行一科目';

-- ========== 会计中心：账簿 ==========

-- 科目期间余额：按科目+期间汇总的余额表（试算平衡/报表数据源）
CREATE TABLE acct_ledger_balance (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    book_id         BIGINT       NOT NULL COMMENT '所属账套ID',
    period_year     INT          NOT NULL COMMENT '会计年度',
    period_month    INT          NOT NULL COMMENT '会计月份',
    subject_id      BIGINT       NOT NULL COMMENT '会计科目ID',
    subject_code    VARCHAR(32)  NOT NULL COMMENT '会计科目编码',
    opening_debit   DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '期初借方余额',
    opening_credit  DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '期初贷方余额',
    period_debit    DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '本期借方发生额',
    period_credit   DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '本期贷方发生额',
    closing_debit   DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '期末借方余额',
    closing_credit  DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '期末贷方余额',
    updated_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE KEY uk_balance (book_id, period_year, period_month, subject_id)
) COMMENT '科目期间余额：总账余额汇总，凭证记账后更新';

-- 明细账流水：已记账凭证按科目展开的逐笔流水（科目明细账查询）
CREATE TABLE acct_ledger_journal (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    book_id         BIGINT       NOT NULL COMMENT '所属账套ID',
    voucher_id      BIGINT       NOT NULL COMMENT '凭证ID',
    voucher_no      VARCHAR(32)  NOT NULL COMMENT '凭证号',
    voucher_date    DATE         NOT NULL COMMENT '凭证日期',
    period_year     INT          NOT NULL COMMENT '会计年度',
    period_month    INT          NOT NULL COMMENT '会计月份',
    subject_id      BIGINT       NOT NULL COMMENT '会计科目ID',
    subject_code    VARCHAR(32)  NOT NULL COMMENT '会计科目编码',
    summary         VARCHAR(256) DEFAULT NULL COMMENT '摘要',
    debit_amount    DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '借方金额',
    credit_amount   DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '贷方金额',
    posted_at       DATETIME     NOT NULL COMMENT '记账时间',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    KEY idx_subject_period (book_id, subject_id, period_year, period_month),
    KEY idx_voucher (voucher_id)
) COMMENT '明细账流水：凭证记账后写入，供科目明细查询';

-- ========== 会计中心：审计 ==========

-- 操作审计：记录凭证/期间/科目等关键操作的谁、何时、做了什么
CREATE TABLE acct_audit_log (
    id            BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    book_id       BIGINT       NOT NULL COMMENT '所属账套ID',
    biz_type      VARCHAR(32)  NOT NULL COMMENT '业务类型：VOUCHER凭证 PERIOD期间 SUBJECT科目',
    biz_id        BIGINT       NOT NULL COMMENT '业务主键ID',
    action        VARCHAR(32)  NOT NULL COMMENT '操作动作，如CREATE/SUBMIT/APPROVE/POST/CLOSE',
    operator      VARCHAR(64)  DEFAULT NULL COMMENT '操作人',
    detail        TEXT COMMENT '操作详情',
    created_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    KEY idx_biz (biz_type, biz_id)
) COMMENT '操作审计日志：会计中心关键操作留痕';

-- ========== 会计中心：缓冲记账 ==========

-- 缓冲队列：账户流水暂存待记账指令，由定时任务/API 批量刷成凭证
CREATE TABLE acct_posting_buffer (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    book_id         BIGINT       NOT NULL COMMENT '所属账套ID',
    account_flow_id BIGINT       NOT NULL COMMENT '关联客户账户流水ID，对应 acc_customer_account_flow.id',
    scene_code      VARCHAR(32)  NOT NULL COMMENT '业务场景码',
    biz_no          VARCHAR(64)  NOT NULL COMMENT '业务单号',
    payload_json    TEXT         NOT NULL COMMENT '待记账指令JSON（PostingInstruction）',
    posting_mode    VARCHAR(16)  NOT NULL DEFAULT 'BUFFERED' COMMENT '记账模式：BUFFERED缓冲记账',
    status          VARCHAR(16)  NOT NULL DEFAULT 'PENDING' COMMENT '处理状态：PENDING待处理 PROCESSED已处理 FAILED失败',
    error_msg       VARCHAR(512) DEFAULT NULL COMMENT '失败原因',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    processed_at    DATETIME     DEFAULT NULL COMMENT '处理完成时间',
    KEY idx_status (status, book_id)
) COMMENT '缓冲记账队列：BUFFERED 模式下延迟生成凭证';

-- ========== 账务模型 7.9.1：内部账户 ==========

-- 内部账户：平台自有资金户，绑定总账科目，单一余额
CREATE TABLE acc_internal_account (
    id            BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    book_id       BIGINT       NOT NULL COMMENT '所属账套ID',
    account_no    VARCHAR(32)  NOT NULL UNIQUE COMMENT '内部账户号',
    account_name  VARCHAR(128) NOT NULL COMMENT '账户名称',
    subject_id    BIGINT       NOT NULL COMMENT '绑定会计科目ID，关联 acct_subject.id',
    balance_dir   VARCHAR(8)   NOT NULL COMMENT '余额方向：DEBIT借方余额 CREDIT贷方余额',
    balance       DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '当前余额',
    currency      VARCHAR(8)   NOT NULL DEFAULT 'CNY' COMMENT '币种',
    status        VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT '状态：ACTIVE/INACTIVE',
    created_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    KEY idx_book (book_id),
    KEY idx_subject (subject_id)
) COMMENT '内部账户：平台内部户，绑定科目与余额方向';

-- 内部账户流水：会计日 + 发生额 + 期初/期末余额
CREATE TABLE acc_internal_account_flow (
    id                  BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    internal_account_id BIGINT         NOT NULL COMMENT '内部账户ID',
    account_no          VARCHAR(32)    NOT NULL COMMENT '账户号冗余',
    book_id             BIGINT         NOT NULL COMMENT '账套ID',
    accounting_date     DATE           NOT NULL COMMENT '会计日',
    scene_code          VARCHAR(32)    NOT NULL COMMENT '业务场景码',
    biz_no              VARCHAR(64)    NOT NULL COMMENT '业务单号',
    idempotent_key      VARCHAR(64)    DEFAULT NULL COMMENT '幂等键',
    direction           VARCHAR(8)     NOT NULL COMMENT 'DEBIT/CREDIT',
    amount              DECIMAL(18,2)  NOT NULL COMMENT '发生额',
    balance_before      DECIMAL(18,2)  NOT NULL COMMENT '期初余额',
    balance_after       DECIMAL(18,2)  NOT NULL COMMENT '期末余额',
    summary             VARCHAR(256)   DEFAULT NULL COMMENT '摘要',
    status              VARCHAR(16)    NOT NULL DEFAULT 'SUCCESS' COMMENT 'SUCCESS/FAILED',
    trans_time          DATETIME       NOT NULL COMMENT '交易时间',
    created_at          DATETIME       NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    UNIQUE KEY uk_idempotent (internal_account_id, idempotent_key),
    KEY idx_account (internal_account_id),
    KEY idx_biz (book_id, biz_no)
) COMMENT '内部账户流水';

-- ========== 账务模型 7.9.1：客户账户 ==========

-- 客户账户：用户/商户钱包，绑定总账科目
CREATE TABLE acc_customer_account (
    id             BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    book_id        BIGINT       NOT NULL COMMENT '所属账套ID',
    account_no     VARCHAR(32)  NOT NULL UNIQUE COMMENT '客户账户号',
    account_name   VARCHAR(128) NOT NULL COMMENT '账户名称',
    subject_id     BIGINT       NOT NULL COMMENT '绑定会计科目ID，关联 acct_subject.id',
    customer_type  VARCHAR(16)  NOT NULL COMMENT 'USER用户 MERCHANT商户',
    owner_id       BIGINT       DEFAULT NULL COMMENT '用户ID或商户ID',
    currency       VARCHAR(8)   NOT NULL DEFAULT 'CNY' COMMENT '币种',
    status         VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT 'ACTIVE/INACTIVE/FROZEN',
    created_at     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    KEY idx_book (book_id),
    KEY idx_owner (customer_type, owner_id)
) COMMENT '客户账户：用户/商户资金户';

-- 客户账户余额：可用 + 冻结
CREATE TABLE acc_customer_balance (
    id                  BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    customer_account_id BIGINT         NOT NULL UNIQUE COMMENT '客户账户ID',
    available_balance   DECIMAL(18,2)  NOT NULL DEFAULT 0 COMMENT '可用金额',
    frozen_balance      DECIMAL(18,2)  NOT NULL DEFAULT 0 COMMENT '冻结金额',
    updated_at          DATETIME       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间'
) COMMENT '客户账户余额';

-- 客户账户流水：会计日 + 可用/冻结期初期末
CREATE TABLE acc_customer_account_flow (
    id                  BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    customer_account_id BIGINT         NOT NULL COMMENT '客户账户ID',
    account_no          VARCHAR(32)    NOT NULL COMMENT '账户号冗余',
    book_id             BIGINT         NOT NULL COMMENT '账套ID',
    accounting_date     DATE           NOT NULL COMMENT '会计日',
    flow_type           VARCHAR(16)    NOT NULL DEFAULT 'NORMAL' COMMENT 'NORMAL/FREEZE/UNFREEZE/DEBIT_FROZEN',
    scene_code          VARCHAR(32)    NOT NULL COMMENT '业务场景码',
    biz_no              VARCHAR(64)    NOT NULL COMMENT '业务单号',
    idempotent_key      VARCHAR(64)    DEFAULT NULL COMMENT '幂等键',
    direction           VARCHAR(8)     NOT NULL COMMENT 'DEBIT/CREDIT',
    amount              DECIMAL(18,2)  NOT NULL COMMENT '发生额',
    avail_before        DECIMAL(18,2)  NOT NULL COMMENT '期初可用金额',
    avail_after         DECIMAL(18,2)  NOT NULL COMMENT '期末可用金额',
    frozen_before       DECIMAL(18,2)  NOT NULL COMMENT '期初冻结金额',
    frozen_after        DECIMAL(18,2)  NOT NULL COMMENT '期末冻结金额',
    freeze_id           BIGINT         DEFAULT NULL COMMENT '关联冻结明细ID',
    currency            VARCHAR(8)     NOT NULL COMMENT '币种',
    summary             VARCHAR(256)   DEFAULT NULL COMMENT '摘要',
    status              VARCHAR(16)    NOT NULL DEFAULT 'SUCCESS' COMMENT 'SUCCESS/FAILED',
    trans_time          DATETIME       NOT NULL COMMENT '交易时间',
    created_at          DATETIME       NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    UNIQUE KEY uk_idempotent (customer_account_id, idempotent_key),
    KEY idx_account (customer_account_id),
    KEY idx_biz (book_id, biz_no)
) COMMENT '客户账户流水';

-- 冻结明细
CREATE TABLE acc_account_freeze (
    id                  BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    freeze_no           VARCHAR(32)  NOT NULL UNIQUE COMMENT '冻结单号',
    customer_account_id BIGINT       NOT NULL COMMENT '客户账户ID',
    amount              DECIMAL(18,2) NOT NULL COMMENT '冻结申请金额',
    remain_amount       DECIMAL(18,2) NOT NULL COMMENT '剩余冻结金额',
    freeze_type         VARCHAR(32)  NOT NULL COMMENT 'AUTH/RISK/SETTLE/DISPUTE',
    freeze_reason       VARCHAR(256) DEFAULT NULL COMMENT '冻结原因',
    biz_no              VARCHAR(64)  NOT NULL COMMENT '业务单号',
    status              VARCHAR(16)  NOT NULL DEFAULT 'FROZEN' COMMENT 'FROZEN/PARTIAL/RELEASED/DEBITED',
    created_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    released_at         DATETIME     DEFAULT NULL COMMENT '解冻/扣款完成时间',
    KEY idx_account (customer_account_id, status)
) COMMENT '冻结明细';

-- ========== 清结算系统 ==========

-- 清算批次：按日或批次汇总待清算交易，便于批量处理
CREATE TABLE clr_clearing_batch (
    id            BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    batch_no      VARCHAR(32)  NOT NULL UNIQUE COMMENT '清算批次号',
    book_id       BIGINT       NOT NULL COMMENT '所属账套ID',
    clearing_date DATE         NOT NULL COMMENT '清算日期',
    total_count   INT          NOT NULL DEFAULT 0 COMMENT '清算总笔数',
    total_amount  DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '清算总金额',
    status        VARCHAR(16)  NOT NULL DEFAULT 'PENDING' COMMENT '批次状态：PENDING待清算 COMPLETED已完成',
    created_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    completed_at  DATETIME     DEFAULT NULL COMMENT '完成时间'
) COMMENT '清算批次：汇总待清算交易，驱动后续结算';

-- 结算单：批次内具体从付款账户到收款账户的划转指令
CREATE TABLE clr_settlement_order (
    id                BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    settlement_no     VARCHAR(32)  NOT NULL UNIQUE COMMENT '结算单号',
    batch_id          BIGINT       NOT NULL COMMENT '所属清算批次ID',
    payer_account_id  BIGINT       NOT NULL COMMENT '付款方账户ID',
    payee_account_id  BIGINT       NOT NULL COMMENT '收款方账户ID',
    amount            DECIMAL(18,2) NOT NULL COMMENT '结算金额',
    currency          VARCHAR(8)   NOT NULL DEFAULT 'CNY' COMMENT '币种代码',
    status            VARCHAR(16)  NOT NULL DEFAULT 'PENDING' COMMENT '结算状态：PENDING待处理 PROCESSING处理中 SETTLED已结算 FAILED失败',
    created_at        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    settled_at        DATETIME     DEFAULT NULL COMMENT '结算完成时间',
    KEY idx_batch (batch_id)
) COMMENT '结算单：执行双边账户划转，sceneCode 通常为 SETTLEMENT_TRANSFER';

-- ========== 运营管理系统 ==========

-- 商户：接入平台的收款主体
CREATE TABLE ops_merchant (
    id            BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    merchant_code VARCHAR(32)  NOT NULL UNIQUE COMMENT '商户编码',
    merchant_name VARCHAR(128) NOT NULL COMMENT '商户名称',
    book_id       BIGINT       NOT NULL COMMENT '所属账套ID',
    status        VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT '状态：ACTIVE启用 INACTIVE停用',
    created_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间'
) COMMENT '商户主档：平台接入的收款商户';

-- 场景码：标识业务交易类型，贯穿账户流水与记账规则
CREATE TABLE ops_scene_code (
    id          BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    scene_code  VARCHAR(32)  NOT NULL UNIQUE COMMENT '场景码，如 TOPUP/BALANCE_PAY/PAY_IN',
    scene_name  VARCHAR(128) NOT NULL COMMENT '场景名称',
    biz_type    VARCHAR(32)  NOT NULL COMMENT '业务类型：PAY支付 REFUND退款 SETTLEMENT结算 TRANSFER转账 RECON对账',
    status      VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT '状态：ACTIVE启用 INACTIVE停用',
    created_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间'
) COMMENT '业务场景码：连接业务指令与记账方案的纽带';

-- ----- from schema-pay-channel.sql -----
-- ========== 支付引擎 npay-core ==========
CREATE TABLE pay_order (
    id                  BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    pay_order_no        VARCHAR(32)  NOT NULL UNIQUE COMMENT '平台支付单号',
    merchant_id         BIGINT       NOT NULL COMMENT '商户ID',
    merchant_order_no   VARCHAR(64)  NOT NULL COMMENT '商户业务订单号',
    trade_order_no      VARCHAR(32)  DEFAULT NULL COMMENT '关联交易单号',
    book_id             BIGINT       NOT NULL COMMENT '账套ID',
    payer_account_id    BIGINT       NOT NULL COMMENT '付款方账户ID',
    payee_account_id    BIGINT       NOT NULL COMMENT '收款方账户ID',
    scene_code          VARCHAR(32)  NOT NULL COMMENT '业务场景码',
    channel_code        VARCHAR(32)  NOT NULL COMMENT '渠道编码',
    fund_source         VARCHAR(16)  NOT NULL DEFAULT 'BALANCE' COMMENT 'BALANCE/EXTERNAL',
    merchant_channel_id BIGINT       DEFAULT NULL COMMENT '商户渠道配置ID',
    amount              DECIMAL(18,2) NOT NULL COMMENT '支付金额',
    currency            VARCHAR(8)   NOT NULL DEFAULT 'CNY' COMMENT '币种',
    subject             VARCHAR(256) DEFAULT NULL COMMENT '商品标题',
    pay_mode            VARCHAR(16)  DEFAULT NULL COMMENT 'MICROPAY/NATIVE/JSAPI/APP/H5',
    client_type         VARCHAR(16)  DEFAULT NULL COMMENT 'POS/H5/PC/MINI/APP/FACE',
    status              VARCHAR(16)  NOT NULL DEFAULT 'INIT' COMMENT 'INIT/PAYING/SUCCESS/FAILED/CLOSED',
    channel_trade_no    VARCHAR(64)  DEFAULT NULL COMMENT '渠道交易号',
    pay_credential      VARCHAR(512) DEFAULT NULL COMMENT '支付凭证',
    idempotent_key      VARCHAR(64)  DEFAULT NULL COMMENT '幂等键',
    error_code          VARCHAR(32)  DEFAULT NULL COMMENT '错误码',
    error_msg           VARCHAR(256) DEFAULT NULL COMMENT '错误信息',
    paid_at             DATETIME     DEFAULT NULL COMMENT '支付成功时间',
    expired_at          DATETIME     DEFAULT NULL COMMENT '过期时间',
    created_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE KEY uk_merchant_order (merchant_id, merchant_order_no),
    UNIQUE KEY uk_idempotent (merchant_id, idempotent_key),
    KEY idx_status (status, created_at),
    KEY idx_trade_order (trade_order_no)
) COMMENT '支付主单';

CREATE TABLE refund_order (
    id                  BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    refund_order_no     VARCHAR(32)  NOT NULL UNIQUE COMMENT '平台退款单号',
    pay_order_no        VARCHAR(32)  NOT NULL COMMENT '原支付单号',
    merchant_id         BIGINT       NOT NULL COMMENT '商户ID',
    merchant_refund_no  VARCHAR(64)  NOT NULL COMMENT '商户退款单号',
    amount              DECIMAL(18,2) NOT NULL COMMENT '退款金额',
    currency            VARCHAR(8)   NOT NULL DEFAULT 'CNY' COMMENT '币种',
    reason              VARCHAR(256) DEFAULT NULL COMMENT '退款原因',
    status              VARCHAR(16)  NOT NULL DEFAULT 'INIT' COMMENT 'INIT/PROCESSING/SUCCESS/FAILED',
    channel_refund_no   VARCHAR(64)  DEFAULT NULL COMMENT '渠道退款号',
    idempotent_key      VARCHAR(64)  DEFAULT NULL COMMENT '幂等键',
    error_code          VARCHAR(32)  DEFAULT NULL COMMENT '错误码',
    error_msg           VARCHAR(256) DEFAULT NULL COMMENT '错误信息',
    refunded_at         DATETIME     DEFAULT NULL COMMENT '退款成功时间',
    created_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE KEY uk_merchant_refund (merchant_id, merchant_refund_no),
    KEY idx_pay_order (pay_order_no)
) COMMENT '退款单';

CREATE TABLE pay_event_log (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    pay_order_no    VARCHAR(32)  NOT NULL COMMENT '支付单号',
    from_status     VARCHAR(16)  DEFAULT NULL COMMENT '原状态',
    to_status       VARCHAR(16)  NOT NULL COMMENT '目标状态',
    event_type      VARCHAR(32)  NOT NULL COMMENT '事件类型',
    event_detail    VARCHAR(512) DEFAULT NULL COMMENT '事件详情',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    KEY idx_pay_order (pay_order_no)
) COMMENT '支付状态事件日志';

-- ========== 渠道网关 npay-channel ==========
CREATE TABLE chn_channel (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    channel_code    VARCHAR(32)  NOT NULL UNIQUE COMMENT '渠道编码',
    channel_name    VARCHAR(64)  NOT NULL COMMENT '渠道名称',
    channel_type    VARCHAR(16)  NOT NULL COMMENT '渠道类型：ONLINE/OFFLINE',
    adapter_bean    VARCHAR(64)  NOT NULL COMMENT 'Spring适配器Bean名',
    status          VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT 'ACTIVE/INACTIVE',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间'
) COMMENT '支付渠道定义';

CREATE TABLE chn_merchant_channel (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    merchant_id     BIGINT       NOT NULL COMMENT '商户ID',
    channel_code    VARCHAR(32)  NOT NULL COMMENT '渠道编码',
    mch_id          VARCHAR(64)  NOT NULL COMMENT '渠道商户号',
    app_id          VARCHAR(64)  DEFAULT NULL COMMENT '渠道应用ID',
    config_json     JSON         DEFAULT NULL COMMENT '密钥等配置JSON',
    status          VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT 'ACTIVE/INACTIVE',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE KEY uk_merchant_channel (merchant_id, channel_code)
) COMMENT '商户渠道配置';

CREATE TABLE chn_invoke_log (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    pay_order_no    VARCHAR(32)  NOT NULL COMMENT '支付单号',
    channel_code    VARCHAR(32)  NOT NULL COMMENT '渠道编码',
    invoke_type     VARCHAR(16)  NOT NULL COMMENT 'PAY/QUERY/REFUND/NOTIFY',
    request_body    TEXT COMMENT '请求报文',
    response_body   TEXT COMMENT '响应报文',
    success         VARCHAR(8)   NOT NULL COMMENT 'YES/NO',
    cost_ms         INT          DEFAULT NULL COMMENT '耗时毫秒',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    KEY idx_pay_order (pay_order_no)
) COMMENT '渠道调用日志';

CREATE TABLE chn_notify_record (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    pay_order_no    VARCHAR(32)  DEFAULT NULL COMMENT '支付单号',
    channel_code    VARCHAR(32)  NOT NULL COMMENT '渠道编码',
    notify_id       VARCHAR(64)  NOT NULL COMMENT '通知唯一标识',
    notify_body     TEXT         NOT NULL COMMENT '通知报文',
    verify_status   VARCHAR(16)  NOT NULL DEFAULT 'PENDING' COMMENT 'PENDING/VERIFIED/REJECTED',
    process_status  VARCHAR(16)  NOT NULL DEFAULT 'PENDING' COMMENT 'PENDING/SUCCESS/FAILED',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    processed_at    DATETIME     DEFAULT NULL COMMENT '处理时间',
    UNIQUE KEY uk_notify (channel_code, notify_id)
) COMMENT '渠道异步通知记录';

-- ----- from schema-cashier.sql -----
-- ========== 收银台 npay-cashier ==========
CREATE TABLE trade_order (
    id                  BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    trade_order_no      VARCHAR(32)  NOT NULL UNIQUE COMMENT '平台交易单号',
    merchant_id         BIGINT       NOT NULL COMMENT '商户ID',
    merchant_order_no   VARCHAR(64)  NOT NULL COMMENT '商户业务订单号',
    book_id             BIGINT       NOT NULL COMMENT '账套ID',
    payer_account_id    BIGINT       NOT NULL COMMENT '付款方账户ID',
    payee_account_id    BIGINT       NOT NULL COMMENT '收款方账户ID',
    scene_code          VARCHAR(32)  NOT NULL COMMENT '业务场景码',
    amount              DECIMAL(18,2) NOT NULL COMMENT '应付金额',
    paid_amount         DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '已付金额',
    currency            VARCHAR(8)   NOT NULL DEFAULT 'CNY' COMMENT '币种',
    subject             VARCHAR(256) DEFAULT NULL COMMENT '商品标题',
    status              VARCHAR(16)  NOT NULL DEFAULT 'WAIT_PAY' COMMENT 'WAIT_PAY/PAYING/PAID/CLOSED/REFUNDED',
    notify_url          VARCHAR(512) DEFAULT NULL COMMENT '业务异步通知地址',
    return_url          VARCHAR(512) DEFAULT NULL COMMENT '支付完成跳转地址',
    client_ip           VARCHAR(64)  DEFAULT NULL COMMENT '客户端IP',
    idempotent_key      VARCHAR(64)  DEFAULT NULL COMMENT '幂等键',
    paid_at             DATETIME     DEFAULT NULL COMMENT '支付完成时间',
    expired_at          DATETIME     DEFAULT NULL COMMENT '过期时间',
    created_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE KEY uk_merchant_order (merchant_id, merchant_order_no),
    UNIQUE KEY uk_idempotent (merchant_id, idempotent_key),
    KEY idx_status (status, created_at)
) COMMENT '业务交易单（收单）';

CREATE TABLE cashier_session (
    id                  BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    session_token       VARCHAR(64)  NOT NULL UNIQUE COMMENT '收银台会话令牌',
    trade_order_no      VARCHAR(32)  NOT NULL COMMENT '交易单号',
    merchant_id         BIGINT       NOT NULL COMMENT '商户ID',
    client_type         VARCHAR(16)  NOT NULL DEFAULT 'H5' COMMENT '终端：PC/H5/APP/MINI',
    status              VARCHAR(16)  NOT NULL DEFAULT 'OPEN' COMMENT 'OPEN/PAYING/COMPLETED/EXPIRED',
    pay_order_no        VARCHAR(32)  DEFAULT NULL COMMENT '最近一次支付单号',
    expired_at          DATETIME     NOT NULL COMMENT '会话过期时间',
    created_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    KEY idx_trade_order (trade_order_no)
) COMMENT '收银台会话';

-- 支付单关联交易单及收银字段

-- ----- from schema-accounting-ruleengine.sql -----
-- 记账模板头
CREATE TABLE acct_accounting_template (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键',
    book_id         BIGINT       NOT NULL COMMENT '账套ID',
    template_code   VARCHAR(32)  NOT NULL COMMENT '模板编码',
    template_name   VARCHAR(128) NOT NULL COMMENT '模板名称',
    status          VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT 'ACTIVE/INACTIVE',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_book_template (book_id, template_code)
) COMMENT '记账模板头';

-- 模板分录行：借贷 + 账户角色 + 科目角色 + 金额表达式
CREATE TABLE acct_accounting_template_line (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    template_id     BIGINT       NOT NULL COMMENT '模板ID',
    line_no         INT          NOT NULL COMMENT '行号',
    dc_flag         VARCHAR(8)   NOT NULL COMMENT 'DEBIT/CREDIT',
    account_role    VARCHAR(32)  NOT NULL COMMENT 'PAYER/PAYEE/PLATFORM_ESCROW/CHANNEL_RECEIVABLE等',
    subject_role    VARCHAR(64)  DEFAULT NULL COMMENT '总账科目角色，可选',
    amount_expr     VARCHAR(16)  NOT NULL DEFAULT 'FULL' COMMENT 'FULL/FEE/PRINCIPAL/NET',
    condition_expr  VARCHAR(256) DEFAULT NULL COMMENT '行级条件，如 channelCode==CMB',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    KEY idx_template (template_id, line_no)
) COMMENT '记账模板分录行';

-- 记账规则：场景+事件+维度 → 模板（最具体优先）
CREATE TABLE acct_accounting_rule (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    book_id         BIGINT       NOT NULL,
    rule_code       VARCHAR(32)  NOT NULL COMMENT '规则编码',
    rule_name       VARCHAR(128) NOT NULL,
    scene_code      VARCHAR(32)  NOT NULL COMMENT '场景码',
    event_code      VARCHAR(32)  NOT NULL DEFAULT 'PAY_SUCCESS' COMMENT '事件码',
    product_code    VARCHAR(32)  DEFAULT NULL COMMENT '产品码，空=不限',
    channel_code    VARCHAR(32)  DEFAULT NULL COMMENT '渠道，空=不限',
    fund_source     VARCHAR(16)  DEFAULT NULL COMMENT 'BALANCE/EXTERNAL，空=不限',
    template_id     BIGINT       NOT NULL COMMENT '关联模板ID',
    posting_mode    VARCHAR(16)  NOT NULL DEFAULT 'REALTIME' COMMENT 'REALTIME/BUFFERED',
    posting_trigger VARCHAR(16)  NOT NULL DEFAULT 'BIZ_ONCE' COMMENT 'BIZ_ONCE/PER_FLOW',
    posting_trigger_direction VARCHAR(8) DEFAULT 'CREDIT' COMMENT 'BIZ_ONCE 触发方向 DEBIT/CREDIT',
    priority        INT          NOT NULL DEFAULT 100 COMMENT '越小越优先',
    status          VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_book_rule (book_id, rule_code),
    KEY idx_match (book_id, scene_code, event_code, status)
) COMMENT '记账规则匹配表';

-- 平台/渠道类账户角色注册（PAYER/PAYEE 由交易上下文账户ID解析）
CREATE TABLE acct_role_account_registry (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    book_id         BIGINT       NOT NULL,
    account_role    VARCHAR(32)  NOT NULL COMMENT 'PLATFORM_ESCROW/CHANNEL_RECEIVABLE等',
    channel_code    VARCHAR(32)  DEFAULT NULL COMMENT '渠道维度，空=默认',
    internal_account_id BIGINT       NOT NULL COMMENT 'acc_internal_account.id',
    account_no          VARCHAR(32)  NOT NULL COMMENT '冗余内部账户号',
    status          VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_role (book_id, account_role, channel_code)
) COMMENT '账户角色→内部户注册表';

-- 科目角色 → 会计科目映射
CREATE TABLE acct_subject_role_mapping (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    book_id         BIGINT       NOT NULL,
    subject_role    VARCHAR(64)  NOT NULL COMMENT 'GL_* 科目角色',
    scene_code      VARCHAR(32)  DEFAULT NULL COMMENT '场景维度',
    channel_code    VARCHAR(32)  DEFAULT NULL COMMENT '渠道维度',
    subject_id      BIGINT       NOT NULL COMMENT 'acct_subject.id',
    priority        INT          NOT NULL DEFAULT 100,
    status          VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    KEY idx_role (book_id, subject_role, status)
) COMMENT '科目角色映射表';

-- ----- from schema-merchant-agreement.sql -----
-- ========== 商户协议（参考支付宝商家入驻条款） ==========

-- 商户协议主表：合作协议 / 分账协议
CREATE TABLE ops_merchant_agreement (
    id                  BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    merchant_id         BIGINT       DEFAULT NULL COMMENT '商户ID，关联 ops_merchant.id；账套模板时为空',
    book_id             BIGINT       NOT NULL COMMENT '所属账套ID',
    agreement_no        VARCHAR(64)  NOT NULL COMMENT '协议编号',
    agreement_type      VARCHAR(32)  NOT NULL COMMENT '协议类型：COOPERATION合作协议 PROFIT_SHARING分账协议',
    agreement_name      VARCHAR(256) NOT NULL COMMENT '协议名称',
    version             VARCHAR(16)  NOT NULL DEFAULT '1.0' COMMENT '协议版本号',
    is_template         VARCHAR(8)   NOT NULL DEFAULT 'N' COMMENT '是否账套标准模板：Y模板 N商户实例',
    status              VARCHAR(16)  NOT NULL DEFAULT 'DRAFT' COMMENT '状态：DRAFT草稿 PENDING待生效 ACTIVE生效中 EXPIRED已过期 TERMINATED已终止',
    effective_date      DATE         NOT NULL COMMENT '生效日期',
    expire_date         DATE         DEFAULT NULL COMMENT '到期日期，空表示长期有效',
    signed_at           DATETIME     DEFAULT NULL COMMENT '签署时间',
    auto_renew          VARCHAR(8)   NOT NULL DEFAULT 'Y' COMMENT '是否自动续期：Y/N',
    renew_notice_days   INT          NOT NULL DEFAULT 30 COMMENT '到期前续签提醒天数',
    parent_agreement_id BIGINT       DEFAULT NULL COMMENT '上级协议ID，分账协议关联合作协议',
    remark              VARCHAR(512) DEFAULT NULL COMMENT '备注',
    created_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE KEY uk_merchant_agreement_no (merchant_id, agreement_no),
    UNIQUE KEY uk_book_template_no (book_id, agreement_no, is_template),
    KEY idx_merchant_type (merchant_id, agreement_type),
    KEY idx_book_template (book_id, is_template, agreement_type),
    KEY idx_book_status (book_id, status)
) COMMENT '商户协议主表：入驻合作与分账等法律/商务协议';

-- 协议条款明细
CREATE TABLE ops_merchant_agreement_term (
    id             BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    agreement_id   BIGINT       NOT NULL COMMENT '协议ID，关联 ops_merchant_agreement.id',
    term_category  VARCHAR(32)  NOT NULL COMMENT '条款分类：SERVICE服务 SETTLEMENT结算 FEE费率 SPLIT分账 WITHDRAW提现 COMPLIANCE合规 LIABILITY责任 DISPUTE争议 OTHER其他',
    term_code      VARCHAR(64)  NOT NULL COMMENT '条款编码',
    term_title     VARCHAR(256) NOT NULL COMMENT '条款标题',
    term_content   TEXT         NOT NULL COMMENT '条款正文',
    sort_no        INT          NOT NULL DEFAULT 0 COMMENT '排序号',
    required_flag  VARCHAR(8)   NOT NULL DEFAULT 'Y' COMMENT '是否必接受：Y/N',
    created_at     DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    KEY idx_agreement_sort (agreement_id, sort_no)
) COMMENT '商户协议条款明细';

-- 分账协议商务参数（费率、分账上限、结算周期等）
CREATE TABLE ops_merchant_split_agreement (
    id                      BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    agreement_id            BIGINT         NOT NULL UNIQUE COMMENT '协议ID，关联 ops_merchant_agreement.id',
    merchant_id             BIGINT         DEFAULT NULL COMMENT '商户ID，模板时为空',
    max_split_ratio         DECIMAL(8,6)   NOT NULL DEFAULT 0.300000 COMMENT '单笔最大分账比例，参考支付宝默认30%',
    platform_service_rate   DECIMAL(8,6)   NOT NULL DEFAULT 0.006000 COMMENT '平台交易技术服务费率，如0.6%',
    channel_fee_rate        DECIMAL(8,6)   NOT NULL DEFAULT 0.000000 COMMENT '渠道成本费率',
    split_settle_mode       VARCHAR(16)    NOT NULL DEFAULT 'DELAYED' COMMENT '分账模式：REALTIME实时 DELAYED延时分账',
    split_settle_cycle      VARCHAR(8)     NOT NULL DEFAULT 'T1' COMMENT '分账结算周期：T0/T1/T7',
    split_valid_days        INT            NOT NULL DEFAULT 180 COMMENT '分账请求有效期（天），参考支付宝180天',
    min_split_amount        DECIMAL(18,2)  NOT NULL DEFAULT 0.01 COMMENT '最小分账金额',
    allow_cross_merchant    VARCHAR(8)     NOT NULL DEFAULT 'N' COMMENT '是否允许跨商户分账：Y/N',
    refund_fee_policy       VARCHAR(16)    NOT NULL DEFAULT 'BY_AGREEMENT' COMMENT '退款手续费政策：NONE/FULL/BY_AGREEMENT',
    created_at              DATETIME       NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at              DATETIME       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    KEY idx_merchant (merchant_id)
) COMMENT '分账协议参数：分账比例、平台费率、结算周期';

-- 提现手续费配置（分账协议附属条款的执行参数）
CREATE TABLE ops_merchant_withdraw_fee (
    id                         BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    agreement_id               BIGINT         NOT NULL UNIQUE COMMENT '协议ID，关联 ops_merchant_agreement.id',
    merchant_id                BIGINT         DEFAULT NULL COMMENT '商户ID，模板时为空',
    fee_charge_mode            VARCHAR(32)    NOT NULL DEFAULT 'PERCENT_PLUS_FIXED' COMMENT '计费模式：PERCENT比例 FIXED固定 PERCENT_PLUS_FIXED比例+固定',
    fee_rate                   DECIMAL(8,6)   NOT NULL DEFAULT 0.001000 COMMENT '提现手续费率，如0.1%',
    fee_fixed                  DECIMAL(18,2)  NOT NULL DEFAULT 0.00 COMMENT '固定手续费（元/笔）',
    min_fee                    DECIMAL(18,2)  NOT NULL DEFAULT 0.10 COMMENT '最低手续费',
    max_fee                    DECIMAL(18,2)  DEFAULT NULL COMMENT '最高手续费封顶，空表示不限',
    free_withdraw_count_monthly INT           NOT NULL DEFAULT 0 COMMENT '每月免费提现笔数',
    withdraw_min_amount        DECIMAL(18,2)  NOT NULL DEFAULT 1.00 COMMENT '单笔最低提现金额',
    withdraw_max_single        DECIMAL(18,2)  NOT NULL DEFAULT 500000.00 COMMENT '单笔最高提现金额',
    withdraw_max_daily         DECIMAL(18,2)  NOT NULL DEFAULT 1000000.00 COMMENT '单日提现累计上限',
    withdraw_arrival           VARCHAR(16)    NOT NULL DEFAULT 'T1' COMMENT '到账时效：REALTIME实时 T1次日',
    fee_bearer                 VARCHAR(16)    NOT NULL DEFAULT 'MERCHANT' COMMENT '手续费承担方：MERCHANT商户 PLATFORM平台',
    created_at                 DATETIME       NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at                 DATETIME       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    KEY idx_merchant (merchant_id)
) COMMENT '商户提现手续费配置';

-- ----- from schema-contract.sql -----
-- ========== 合同模块：平台-商户 / 平台-客户协议 ==========
-- 正文占位符格式：#变量名:默认值#，如 #splitRatio:10%#；运行时由 params JSON 覆盖默认值

CREATE TABLE ops_contract (
    id                BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    book_id           BIGINT       NOT NULL COMMENT '账套ID',
    contract_type     VARCHAR(32)  NOT NULL COMMENT '合同类型：PLATFORM_MERCHANT平台-商户 PLATFORM_CUSTOMER平台-客户',
    contract_no       VARCHAR(64)  NOT NULL COMMENT '合同编号，账套内唯一',
    contract_name     VARCHAR(256) NOT NULL COMMENT '合同名称',
    merchant_id       BIGINT       DEFAULT NULL COMMENT '商户ID（PLATFORM_MERCHANT 必填）',
    customer_id       BIGINT       DEFAULT NULL COMMENT '客户/用户ID（PLATFORM_CUSTOMER 可选）',
    contract_content  TEXT         NOT NULL COMMENT '合同正文，占位符 #key:default#',
    params            TEXT         COMMENT '变量 JSON，覆盖占位符默认值',
    status            VARCHAR(16)  NOT NULL DEFAULT 'DRAFT' COMMENT 'DRAFT草稿 ACTIVE生效 EXPIRED过期 TERMINATED终止',
    ext               TEXT         COMMENT '扩展信息 JSON',
    effective_date    DATE         DEFAULT NULL COMMENT '生效日期',
    expire_date       DATE         DEFAULT NULL COMMENT '失效日期',
    signed_at         DATETIME     DEFAULT NULL COMMENT '签署时间',
    created_at        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE KEY uk_book_contract_no (book_id, contract_no),
    KEY idx_merchant (merchant_id, contract_type, status),
    KEY idx_customer (customer_id, contract_type, status),
    KEY idx_book_type (book_id, contract_type, status)
) COMMENT '合同：平台与商户/客户协议，正文模板+JSON变量';

-- ----- from schema-demo-account.sql -----
-- npay-demo 演示账户表
CREATE TABLE IF NOT EXISTS demo_account (
    id              BIGINT          NOT NULL AUTO_INCREMENT PRIMARY KEY COMMENT '主键',
    account_no      VARCHAR(32)     NOT NULL COMMENT '账户号',
    balance         DECIMAL(18,2)   NOT NULL DEFAULT 0 COMMENT '可用余额',
    frozen_balance  DECIMAL(18,2)   NOT NULL DEFAULT 0 COMMENT '冻结余额',
    status          VARCHAR(16)     NOT NULL DEFAULT 'ACTIVE' COMMENT '状态: ACTIVE/SUSPENDED/CLOSED',
    version         BIGINT          NOT NULL DEFAULT 1 COMMENT '乐观锁版本号',
    created_at      DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at      DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE KEY uk_demo_account_no (account_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='演示模块账户表';

-- ----- from schema-demo-mq-local-tx.sql -----
-- RocketMQ 本地事务状态：事务编号 + 状态 + 消息体
CREATE TABLE IF NOT EXISTS demo_mq_local_tx (
    id              BIGINT          NOT NULL AUTO_INCREMENT PRIMARY KEY COMMENT '主键',
    tx_no           VARCHAR(64)     NOT NULL COMMENT '事务唯一编号',
    state           VARCHAR(16)     NOT NULL COMMENT 'TRYING/COMMITTED/ROLLBACK',
    message_body    TEXT            NOT NULL COMMENT '消息体 JSON',
    created_at      DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at      DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE KEY uk_demo_mq_local_tx_no (tx_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='演示模块 RocketMQ 本地事务表';

-- ----- from npay-profit-sharing-schema.sql -----
-- =============================================================================
-- NPAY 分账模块（npay-profit-sharing）
-- 设计原则：规则可配置、执行顺序固定（现金瀑布）、金额精准拆分、逆向闭环、账务联动
-- 分层：基础信息层 → 计算规则层 → 执行优先级层 → 结果落地层
-- 与记账凭证分拆区分：本模块面向「资金分账到多方账户」
-- =============================================================================

-- -----------------------------------------------------------------------------
-- 一、基础信息层：参与方、基数、扣项字典
-- -----------------------------------------------------------------------------

-- 分账参与方档案（收款方/平台/渠道/服务商/营销方等）
CREATE TABLE ps_party (
    id                BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    book_id           BIGINT       NOT NULL COMMENT '所属账套ID，关联 acct_book.id',
    party_code        VARCHAR(32)  NOT NULL COMMENT '参与方编码，账套内唯一',
    party_name        VARCHAR(128) NOT NULL COMMENT '参与方名称',
    party_type        VARCHAR(32)  NOT NULL COMMENT '主体类型：MERCHANT商户 STORE门店 CHANNEL渠道 PLATFORM平台 SERVICE_PROVIDER服务商 CAPITAL资方 MARKETING营销方 OTHER',
    account_bind_type VARCHAR(32)  NOT NULL COMMENT '账户绑定类型：EXTERNAL_MERCHANT外部商户户 INTERNAL内部户 SUPERVISED监管户 TRANSITION过渡户',
    settlement_mode   VARCHAR(16)  NOT NULL DEFAULT 'T1' COMMENT '结算属性：T0实时 T1/T3/T7批量 TN',
    allow_advance     TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否允许平台垫资：0否 1是',
    allow_freeze      TINYINT(1)   NOT NULL DEFAULT 1 COMMENT '分账入账是否允许冻结：0否 1是',
    tail_diff_account_id BIGINT    DEFAULT NULL COMMENT '尾差归集账户ID（可选，空则走平台默认尾差户）',
    status            VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT '状态：ACTIVE/INACTIVE',
    remark            VARCHAR(256) DEFAULT NULL COMMENT '备注',
    created_at        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE KEY uk_book_party (book_id, party_code),
    KEY idx_type (book_id, party_type, status)
) COMMENT '分账参与方：预先维护的分账收款主体档案';

-- 参与方与业务账户绑定（对接 acc_account / 外部商户号）
CREATE TABLE ps_party_account (
    id                  BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    party_id            BIGINT       NOT NULL COMMENT '参与方ID，关联 ps_party.id',
    book_id             BIGINT       NOT NULL COMMENT '账套ID冗余',
    account_id          BIGINT       DEFAULT NULL COMMENT '内部账户ID，关联 acc_account.id；外部户可为空',
    external_account_no VARCHAR(64)  DEFAULT NULL COMMENT '外部商户号/子商户号（渠道侧）',
    currency            VARCHAR(8)   NOT NULL DEFAULT 'CNY' COMMENT '币种',
    is_default          TINYINT(1)   NOT NULL DEFAULT 1 COMMENT '是否默认收款账户：1是 0否',
    status              VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT '状态：ACTIVE/INACTIVE/FROZEN',
    created_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    KEY idx_party (party_id, status),
    KEY idx_account (account_id)
) COMMENT '参与方账户绑定：分账资金落地目标账户';

-- 分账基数类型配置（规则级可引用，支持单选/组合扩展）
CREATE TABLE ps_base_amount_def (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    book_id         BIGINT       NOT NULL COMMENT '账套ID',
    base_code       VARCHAR(32)  NOT NULL COMMENT '基数编码，如 TXN_FULL/ORDER_ORIGIN/NET_RECEIVED',
    base_name       VARCHAR(128) NOT NULL COMMENT '基数名称',
    base_type       VARCHAR(32)  NOT NULL COMMENT '基数类型：TXN_FULL交易全额 ORDER_ORIGIN订单原价 NET_RECEIVED实收净额 TIERED阶梯基数',
    calc_expression VARCHAR(512) DEFAULT NULL COMMENT '组合基数表达式（扩展用），如 NET=TXN_FULL-CHANNEL_FEE',
    status          VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT '状态',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    UNIQUE KEY uk_book_code (book_id, base_code)
) COMMENT '分账基数定义：按什么金额拆分（规则前置配置）';

-- 前置扣项类型字典（渠道费/服务费/税费/固定扣款）
CREATE TABLE ps_deduction_type (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    book_id         BIGINT       NOT NULL COMMENT '账套ID',
    deduction_code  VARCHAR(32)  NOT NULL COMMENT '扣项编码，如 CHANNEL_FEE/SERVICE_FEE/TAX/FIXED_MGMT',
    deduction_name  VARCHAR(128) NOT NULL COMMENT '扣项名称',
    default_seq     INT          NOT NULL DEFAULT 10 COMMENT '默认瀑布顺序（越小越先扣）',
    status          VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT '状态',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    UNIQUE KEY uk_book_ded (book_id, deduction_code)
) COMMENT '前置扣项字典：行业通用成本项，瀑布第一层';

-- -----------------------------------------------------------------------------
-- 二、计算规则层 + 三、路由与优先级：规则集、路由、扣项、分账行、阶梯、封顶保底、营销
-- -----------------------------------------------------------------------------

-- 分账规则集（版本化配置头）
CREATE TABLE ps_rule_set (
    id                BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    book_id           BIGINT       NOT NULL COMMENT '账套ID',
    rule_set_code     VARCHAR(32)  NOT NULL COMMENT '规则集编码，账套内唯一',
    rule_set_name     VARCHAR(128) NOT NULL COMMENT '规则集名称',
    version_no        INT          NOT NULL DEFAULT 1 COMMENT '版本号，发布递增',
    base_amount_type  VARCHAR(32)  NOT NULL DEFAULT 'TXN_FULL' COMMENT '默认基数：TXN_FULL/ORDER_ORIGIN/NET_RECEIVED/TIERED',
    route_priority    INT          NOT NULL DEFAULT 100 COMMENT '路由优先级，数值越小越优先（专属>活动>渠道>默认）',
    rule_level        VARCHAR(16)  NOT NULL DEFAULT 'DEFAULT' COMMENT '规则层级：EXCLUSIVE专属 ACTIVITY活动 CHANNEL渠道 DEFAULT平台默认',
    effective_from    DATETIME     NOT NULL COMMENT '生效开始时间',
    effective_to      DATETIME     DEFAULT NULL COMMENT '失效时间，空表示长期有效',
    percent_sum_limit DECIMAL(5,2) NOT NULL DEFAULT 100.00 COMMENT '分账比例总和上限校验（%）',
    tail_party_id     BIGINT       DEFAULT NULL COMMENT '尾差归集参与方ID，空则用平台内部尾差户',
    scene_code        VARCHAR(32)  DEFAULT NULL COMMENT '关联记账场景码（账务联动）',
    status            VARCHAR(16)  NOT NULL DEFAULT 'DRAFT' COMMENT 'DRAFT草稿 PUBLISHED已发布 OFFLINE已下线',
    remark            VARCHAR(512) DEFAULT NULL COMMENT '规则说明',
    created_at        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    published_at      DATETIME     DEFAULT NULL COMMENT '发布时间',
    UNIQUE KEY uk_book_code_ver (book_id, rule_set_code, version_no),
    KEY idx_effective (book_id, status, effective_from, effective_to)
) COMMENT '分账规则集：可版本化、定时上下线的配置头';

-- 规则路由：多维度匹配（商户+产品+渠道+活动+地区）
CREATE TABLE ps_rule_route (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    rule_set_id     BIGINT       NOT NULL COMMENT '规则集ID，关联 ps_rule_set.id',
    merchant_id     BIGINT       DEFAULT NULL COMMENT '商户ID，空=不限',
    product_type    VARCHAR(32)  DEFAULT NULL COMMENT '产品类型，空=不限',
    channel_code    VARCHAR(32)  DEFAULT NULL COMMENT '支付渠道，空=不限',
    activity_id     VARCHAR(64)  DEFAULT NULL COMMENT '活动ID，空=不限',
    region_code     VARCHAR(16)  DEFAULT NULL COMMENT '地区编码，空=不限',
    match_priority  INT          NOT NULL DEFAULT 100 COMMENT '匹配优先级，越小越优先',
    status          VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT '状态',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    KEY idx_rule (rule_set_id),
    KEY idx_match (merchant_id, channel_code, activity_id, status)
) COMMENT '规则路由：专属规则>活动>渠道>默认 的维度匹配';

-- 规则绑定的前置扣项（瀑布：校验通过后第一步扣费）
CREATE TABLE ps_rule_deduction (
    id                BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    rule_set_id       BIGINT       NOT NULL COMMENT '规则集ID',
    seq_no            INT          NOT NULL COMMENT '执行顺序，越小越先执行（现金瀑布）',
    deduction_code    VARCHAR(32)  NOT NULL COMMENT '扣项编码，关联 ps_deduction_type.deduction_code',
    deduction_name    VARCHAR(128) NOT NULL COMMENT '扣项展示名',
    calc_type         VARCHAR(16)  NOT NULL COMMENT '计算方式：PERCENT比例 FIXED固定',
    calc_value        DECIMAL(18,6) NOT NULL COMMENT '比例(%)或固定金额',
    base_amount_type  VARCHAR(32)  DEFAULT NULL COMMENT '覆盖规则默认基数，空则继承 ps_rule_set.base_amount_type',
    cap_per_order     DECIMAL(18,2) DEFAULT NULL COMMENT '单订单扣项封顶',
    floor_per_order   DECIMAL(18,2) DEFAULT NULL COMMENT '单订单扣项保底',
    receiver_party_id BIGINT       DEFAULT NULL COMMENT '扣项收入方参与方ID（如渠道收手续费）',
    txn_code          VARCHAR(16)  DEFAULT NULL COMMENT '记账交易码（可选，联动会计引擎）',
    status            VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT '状态',
    created_at        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    UNIQUE KEY uk_rule_seq (rule_set_id, seq_no),
    KEY idx_rule (rule_set_id, status)
) COMMENT '规则前置扣项：渠道费/税费/固定服务费，优先于利润分账';

-- 规则核心分账行（瀑布：扣项后的利润拆分）
CREATE TABLE ps_rule_allocation (
    id                BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    rule_set_id       BIGINT       NOT NULL COMMENT '规则集ID',
    seq_no            INT          NOT NULL COMMENT '执行顺序；REMAINDER 类型必须最大',
    party_id          BIGINT       NOT NULL COMMENT '收款参与方ID，关联 ps_party.id',
    alloc_type        VARCHAR(16)  NOT NULL COMMENT '分账类型：PERCENT固定比例 FIXED固定金额 TIERED阶梯 REMAINDER剩余',
    calc_value        DECIMAL(18,6) DEFAULT NULL COMMENT '比例(%)或固定金额；阶梯/剩余可为空',
    percent_of_remain TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否按「扣项后余额」计算比例：1是 0按原始基数',
    cap_per_order     DECIMAL(18,2) DEFAULT NULL COMMENT '单订单分得封顶',
    floor_per_order   DECIMAL(18,2) DEFAULT NULL COMMENT '单订单分得保底',
    cap_per_day       DECIMAL(18,2) DEFAULT NULL COMMENT '单日单主体封顶（风控）',
    precision_scale   INT          NOT NULL DEFAULT 2 COMMENT '金额精度小数位',
    precision_mode    VARCHAR(16)  NOT NULL DEFAULT 'HALF_UP' COMMENT '舍入：HALF_UP/HALF_DOWN/FLOOR/CEILING/DOWN',
    min_amount_unit   DECIMAL(18,6) NOT NULL DEFAULT 0.010000 COMMENT '最小计量单位（分）',
    txn_code          VARCHAR(16)  DEFAULT NULL COMMENT '记账交易码',
    status            VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT '状态',
    created_at        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    UNIQUE KEY uk_rule_alloc_seq (rule_set_id, seq_no),
    KEY idx_party (party_id)
) COMMENT '核心分账配置：固定比例/固定金额/剩余归集等';

-- 阶梯分润区间（关联某条分账行或整规则）
CREATE TABLE ps_rule_tier (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    rule_set_id     BIGINT       NOT NULL COMMENT '规则集ID',
    allocation_id   BIGINT       DEFAULT NULL COMMENT '关联分账行ID；空表示规则级阶梯基数',
    tier_type       VARCHAR(32)  NOT NULL COMMENT '阶梯维度：ORDER_AMOUNT单笔金额 MONTHLY_CUMULATIVE月累计额 MONTHLY_ORDER_COUNT月累计单量',
    amount_min      DECIMAL(18,2) NOT NULL COMMENT '区间下限（含）',
    amount_max      DECIMAL(18,2) DEFAULT NULL COMMENT '区间上限（含），空表示无上限',
    calc_type       VARCHAR(16)  NOT NULL DEFAULT 'PERCENT' COMMENT '区间内计算方式',
    calc_value      DECIMAL(18,6) NOT NULL COMMENT '区间内比例或固定额',
    seq_no          INT          NOT NULL DEFAULT 1 COMMENT '区间排序',
    status          VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT '状态',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    KEY idx_alloc (allocation_id),
    KEY idx_rule (rule_set_id, tier_type, seq_no)
) COMMENT '阶梯分润：按订单金额或月累计切换比例';

-- 营销补贴规则（券/红包承担方）
CREATE TABLE ps_rule_subsidy (
    id                  BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    rule_set_id         BIGINT       NOT NULL COMMENT '规则集ID',
    subsidy_code        VARCHAR(32)  NOT NULL COMMENT '补贴规则编码',
    subsidy_name        VARCHAR(128) NOT NULL COMMENT '补贴名称',
    bearer_type         VARCHAR(16)  NOT NULL COMMENT '承担方：PLATFORM平台 MERCHANT商户 MIXED混合',
    platform_ratio      DECIMAL(5,2) DEFAULT NULL COMMENT '混合时平台承担比例(%)',
    merchant_ratio      DECIMAL(5,2) DEFAULT NULL COMMENT '混合时商户承担比例(%)',
    platform_party_id   BIGINT       DEFAULT NULL COMMENT '平台营销费用户参与方',
    merchant_party_id   BIGINT       DEFAULT NULL COMMENT '商户承担方（默认可取主商户）',
    seq_no              INT          NOT NULL DEFAULT 900 COMMENT '瀑布顺序，通常在分账后、尾差前',
    txn_code            VARCHAR(16)  DEFAULT NULL COMMENT '补贴记账交易码',
    status              VARCHAR(16)  NOT NULL DEFAULT 'ACTIVE' COMMENT '状态',
    created_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    UNIQUE KEY uk_rule_sub (rule_set_id, subsidy_code)
) COMMENT '营销补贴：平台/商户/混合承担，联动账务科目';

-- 规则发布校验记录（配置阶段拦截比例总和异常等）
CREATE TABLE ps_rule_validate_log (
    id            BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    rule_set_id   BIGINT       NOT NULL COMMENT '规则集ID',
    validate_type VARCHAR(32)  NOT NULL COMMENT '校验类型：PERCENT_SUM/CAP_FLOOR/TIER_GAP/ROUTE_CONFLICT',
    passed        TINYINT(1)   NOT NULL COMMENT '是否通过：1是 0否',
    message       VARCHAR(512) NOT NULL COMMENT '校验结果说明',
    created_at    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    KEY idx_rule (rule_set_id, created_at)
) COMMENT '规则发布校验日志：禁止违规规则上线';

-- -----------------------------------------------------------------------------
-- 四、结果落地层：分账单、快照、明细、尾差、退款回冲、异常挂账
-- -----------------------------------------------------------------------------

-- 分账主单（一笔支付对应一次分账任务，幂等）
CREATE TABLE ps_split_order (
    id                  BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    split_no            VARCHAR(32)  NOT NULL UNIQUE COMMENT '分账单号',
    book_id             BIGINT       NOT NULL COMMENT '账套ID',
    biz_no              VARCHAR(64)  NOT NULL COMMENT '业务单号（支付单/交易单）',
    pay_order_no        VARCHAR(32)  DEFAULT NULL COMMENT '平台支付单号',
    merchant_id         BIGINT       DEFAULT NULL COMMENT '商户ID',
    rule_set_id         BIGINT       NOT NULL COMMENT '命中规则集ID',
    rule_set_version    INT          NOT NULL COMMENT '命中规则版本',
    snapshot_id         BIGINT       DEFAULT NULL COMMENT '规则快照ID',
    base_amount_type    VARCHAR(32)  NOT NULL COMMENT '实际使用基数类型',
    base_amount         DECIMAL(18,2) NOT NULL COMMENT '分账基数金额',
    deducted_amount     DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '前置扣项合计',
    allocated_amount    DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '已分账金额合计（不含尾差）',
    subsidy_amount      DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '补贴划转合计',
    tail_diff_amount    DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '尾差金额（归集平台尾差户）',
    currency            VARCHAR(8)   NOT NULL DEFAULT 'CNY' COMMENT '币种',
    exec_mode           VARCHAR(16)  NOT NULL DEFAULT 'ASYNC' COMMENT '执行模式：SYNC同步 ASYNC异步 BATCH批量',
    status              VARCHAR(16)  NOT NULL DEFAULT 'PENDING' COMMENT 'PENDING待处理 CALCULATED已试算 EXECUTING执行中 SUCCESS成功 FAILED失败 PARTIAL部分成功 REVERSED已回冲',
    idempotent_key      VARCHAR(64)  NOT NULL COMMENT '幂等键：merchant_id+biz_no 或 pay_order_no',
    error_code          VARCHAR(32)  DEFAULT NULL COMMENT '失败错误码',
    error_msg           VARCHAR(256) DEFAULT NULL COMMENT '失败原因',
    accounting_status   VARCHAR(16)  NOT NULL DEFAULT 'PENDING' COMMENT '账务同步：PENDING/SUCCESS/FAILED',
    voucher_id          BIGINT       DEFAULT NULL COMMENT '关联会计凭证ID',
    split_at            DATETIME     DEFAULT NULL COMMENT '分账完成时间',
    created_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE KEY uk_idempotent (book_id, idempotent_key),
    KEY idx_biz (book_id, biz_no),
    KEY idx_status (status, created_at)
) COMMENT '分账主单：一次分账任务的全局状态与金额汇总';

-- 分账规则快照（跨日退款按当日规则回冲）
CREATE TABLE ps_split_snapshot (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    split_order_id  BIGINT       NOT NULL COMMENT '分账单ID',
    rule_set_id     BIGINT       NOT NULL COMMENT '规则集ID',
    version_no      INT          NOT NULL COMMENT '版本号',
    snapshot_json   JSON         NOT NULL COMMENT '完整规则 JSON（扣项+分账+阶梯+补贴）',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    UNIQUE KEY uk_order (split_order_id)
) COMMENT '分账快照：执行时固化规则，退款回冲禁止用新规则';

-- 分账明细（瀑布每一段的落地记录）
CREATE TABLE ps_split_detail (
    id                  BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    split_order_id      BIGINT       NOT NULL COMMENT '分账单ID',
    detail_no           VARCHAR(32)  NOT NULL COMMENT '明细号',
    exec_phase          VARCHAR(16)  NOT NULL COMMENT '执行阶段：DEDUCTION扣项 ALLOCATION分账 SUBSIDY补贴 TAIL尾差',
    seq_no              INT          NOT NULL COMMENT '阶段内顺序',
    party_id            BIGINT       DEFAULT NULL COMMENT '参与方ID',
    party_account_id    BIGINT       DEFAULT NULL COMMENT '落地账户绑定ID',
    target_account_id   BIGINT       DEFAULT NULL COMMENT '实际入账 acc_account.id',
    deduction_code      VARCHAR(32)  DEFAULT NULL COMMENT '扣项编码（扣项阶段）',
    alloc_type          VARCHAR(16)  DEFAULT NULL COMMENT '分账计算类型',
    calc_value_snapshot DECIMAL(18,6) DEFAULT NULL COMMENT '计算参数快照',
    amount              DECIMAL(18,2) NOT NULL COMMENT '本条金额（正数）',
    direction           VARCHAR(8)   NOT NULL DEFAULT 'OUT' COMMENT '相对待分资金池：OUT划出 IN划入',
    status              VARCHAR(16)  NOT NULL DEFAULT 'PENDING' COMMENT 'PENDING/SUCCESS/FAILED/SUSPENDED挂账',
    settlement_no       VARCHAR(32)  DEFAULT NULL COMMENT '关联 clr_settlement_order.settlement_no',
    txn_code            VARCHAR(16)  DEFAULT NULL COMMENT '记账交易码',
    fail_reason         VARCHAR(256) DEFAULT NULL COMMENT '失败/挂账原因',
    executed_at         DATETIME     DEFAULT NULL COMMENT '执行完成时间',
    created_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    UNIQUE KEY uk_detail_no (detail_no),
    KEY idx_order (split_order_id, exec_phase, seq_no),
    KEY idx_party (party_id, status)
) COMMENT '分账明细：瀑布各阶段逐笔留痕，供对账审计';

-- 尾差专户归集记录
CREATE TABLE ps_tail_diff_log (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    split_order_id  BIGINT       NOT NULL COMMENT '分账单ID',
    tail_party_id   BIGINT       NOT NULL COMMENT '尾差归集参与方',
    tail_amount     DECIMAL(18,6) NOT NULL COMMENT '尾差金额（分/厘）',
    currency        VARCHAR(8)   NOT NULL DEFAULT 'CNY' COMMENT '币种',
    account_id      BIGINT       NOT NULL COMMENT '尾差户账户ID',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    KEY idx_order (split_order_id)
) COMMENT '尾差日志：四舍五入差额统一归集，保证总分一致';

-- 分账退款/撤销主单（逆向流程）
CREATE TABLE ps_split_refund (
    id                  BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    refund_no           VARCHAR(32)  NOT NULL UNIQUE COMMENT '回冲单号',
    original_split_id   BIGINT       NOT NULL COMMENT '原分账单ID',
    original_split_no   VARCHAR(32)  NOT NULL COMMENT '原分账单号冗余',
    refund_biz_no       VARCHAR(64)  NOT NULL COMMENT '退款业务单号',
    refund_type         VARCHAR(16)  NOT NULL COMMENT 'FULL全额 PARTIAL部分',
    refund_amount       DECIMAL(18,2) NOT NULL COMMENT '退款金额',
    fee_refund_policy   VARCHAR(16)  NOT NULL DEFAULT 'BY_AGREEMENT' COMMENT '手续费退回：NONE不退 FULL全退 BY_AGREEMENT按协议',
    status              VARCHAR(16)  NOT NULL DEFAULT 'PENDING' COMMENT 'PENDING/SUCCESS/FAILED/PARTIAL',
    snapshot_id         BIGINT       NOT NULL COMMENT '使用原分账快照回冲',
    idempotent_key      VARCHAR(64)  NOT NULL COMMENT '幂等键',
    error_msg           VARCHAR(256) DEFAULT NULL COMMENT '失败原因',
    reversed_at         DATETIME     DEFAULT NULL COMMENT '回冲完成时间',
    created_at          DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    UNIQUE KEY uk_refund_idem (original_split_id, idempotent_key),
    KEY idx_original (original_split_no)
) COMMENT '分账回冲主单：全额/部分退款逆向';

-- 分账回冲明细（原路按比例扣回）
CREATE TABLE ps_split_refund_detail (
    id                    BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    refund_id             BIGINT       NOT NULL COMMENT '回冲单ID',
    original_detail_id    BIGINT       NOT NULL COMMENT '原分账明细ID',
    party_id              BIGINT       NOT NULL COMMENT '参与方',
    reverse_amount        DECIMAL(18,2) NOT NULL COMMENT '回冲金额',
    status                VARCHAR(16)  NOT NULL DEFAULT 'PENDING' COMMENT '状态',
    fail_reason           VARCHAR(256) DEFAULT NULL COMMENT '余额不足等挂账原因',
    suspense_account_id   BIGINT       DEFAULT NULL COMMENT '长短款专户（回冲失败挂账）',
    created_at            DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    KEY idx_refund (refund_id),
    KEY idx_original (original_detail_id)
) COMMENT '分账回冲明细：按原比例从各收款方扣回';

-- 异常资金挂账（账户冻结/销户/余额不足）
CREATE TABLE ps_split_suspense (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    split_order_id  BIGINT       DEFAULT NULL COMMENT '分账单ID',
    refund_id       BIGINT       DEFAULT NULL COMMENT '回冲单ID',
    detail_id       BIGINT       DEFAULT NULL COMMENT '关联明细ID',
    suspense_type   VARCHAR(32)  NOT NULL COMMENT '类型：ACCOUNT_FROZEN账户异常 INSUFFICIENT_BALANCE余额不足 CONFIG_ERROR配置错误',
    amount          DECIMAL(18,2) NOT NULL COMMENT '挂账金额',
    transition_account_id BIGINT NOT NULL COMMENT '过渡内部户',
    status          VARCHAR(16)  NOT NULL DEFAULT 'OPEN' COMMENT 'OPEN待处理 RETRIED已重试 CLOSED已结案',
    retry_count     INT          NOT NULL DEFAULT 0 COMMENT '重试次数',
    last_retry_at   DATETIME     DEFAULT NULL COMMENT '上次重试时间',
    alert_sent      TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否已告警',
    remark          VARCHAR(256) DEFAULT NULL COMMENT '备注',
    created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    KEY idx_status (status, created_at)
) COMMENT '分账异常挂账：过渡户兜底 + 自动重试 + 告警';

-- 月累计度量（阶梯分润辅助表，按商户+参与方维度）
CREATE TABLE ps_monthly_volume (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT COMMENT '主键ID',
    book_id         BIGINT       NOT NULL COMMENT '账套ID',
    merchant_id     BIGINT       NOT NULL COMMENT '商户ID',
    party_id        BIGINT       DEFAULT NULL COMMENT '参与方ID，空表示商户整体',
    volume_month    CHAR(7)      NOT NULL COMMENT '月份 yyyy-MM',
    cumulative_amount DECIMAL(18,2) NOT NULL DEFAULT 0 COMMENT '月累计交易额',
    cumulative_order_count INT NOT NULL DEFAULT 0 COMMENT '月累计分账成功笔数（阶梯单量）',
    updated_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE KEY uk_vol (book_id, merchant_id, party_id, volume_month)
) COMMENT '月累计 volume：阶梯分润（金额/单量）计算依据';

