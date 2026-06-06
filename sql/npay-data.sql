-- =============================================================================
-- npay 初始化数据（自动生成，勿手改；源文件见 sql/data*.sql）
-- 生成: python3 scripts/generate-init-sql.py
-- =============================================================================

USE `npay`;

-- ----- from data.sql -----
INSERT INTO acct_book (book_code, book_name, currency, fiscal_year, status)
VALUES ('DEFAULT', '默认账套', 'CNY', 2026, 'ACTIVE');
SET @book_id = LAST_INSERT_ID();

INSERT INTO acct_period (book_id, period_year, period_month, start_date, end_date, status)
VALUES
(@book_id, 2026, 1, '2026-01-01', '2026-01-31', 'OPEN'),
(@book_id, 2026, 2, '2026-02-01', '2026-02-28', 'OPEN'),
(@book_id, 2026, 3, '2026-03-01', '2026-03-31', 'OPEN');

INSERT INTO acct_subject (book_id, subject_code, subject_name, parent_id, subject_type, balance_dir, level_num, is_leaf, status) VALUES
(@book_id, '1001', '库存现金', 0, 'ASSET', 'DEBIT', 1, 'LEAF', 'ACTIVE'),
(@book_id, '1002', '银行存款', 0, 'ASSET', 'DEBIT', 1, 'LEAF', 'ACTIVE'),
(@book_id, '1122', '应收账款', 0, 'ASSET', 'DEBIT', 1, 'LEAF', 'ACTIVE'),
(@book_id, '11222004', '应收账款-渠道-招行快捷', 0, 'ASSET', 'DEBIT', 1, 'LEAF', 'ACTIVE'),
(@book_id, '2202', '应付账款', 0, 'LIABILITY', 'CREDIT', 1, 'LEAF', 'ACTIVE'),
(@book_id, '4001', '实收资本', 0, 'EQUITY', 'CREDIT', 1, 'LEAF', 'ACTIVE'),
(@book_id, '6001', '主营业务收入', 0, 'INCOME', 'CREDIT', 1, 'LEAF', 'ACTIVE'),
(@book_id, '6401', '主营业务成本', 0, 'EXPENSE', 'DEBIT', 1, 'LEAF', 'ACTIVE'),
(@book_id, '6601', '销售费用', 0, 'EXPENSE', 'DEBIT', 1, 'LEAF', 'ACTIVE');

INSERT INTO ops_merchant (merchant_code, merchant_name, book_id, status)
VALUES ('M001', '演示商户', @book_id, 'ACTIVE');

INSERT INTO ops_scene_code (scene_code, scene_name, biz_type, status) VALUES
('PAY_IN', '入款', 'PAY', 'ACTIVE'),
('PAY_OUT', '出款', 'PAY', 'ACTIVE'),
('SETTLEMENT_TRANSFER', '结算划转', 'SETTLEMENT', 'ACTIVE'),
('BALANCE_PAY', '余额支付', 'PAY', 'ACTIVE'),
('REFUND', '退款', 'PAY', 'ACTIVE'),
('TOPUP', '充值', 'PAY', 'ACTIVE');

INSERT INTO acc_internal_account (account_no, account_name, book_id, subject_id, balance_dir, balance, currency, status)
SELECT 'ACC_PLATFORM_01', '平台备付金内部户', @book_id, s.id, 'DEBIT', 1000000.00, 'CNY', 'ACTIVE'
FROM acct_subject s WHERE s.book_id = @book_id AND s.subject_code = '1002';
SET @internal_platform_id = LAST_INSERT_ID();

INSERT INTO acct_subject (book_id, subject_code, subject_name, parent_id, subject_type, balance_dir, level_num, is_leaf, status) VALUES
(@book_id, '22021001', '应付账款-备付金-个人账户', 0, 'LIABILITY', 'CREDIT', 1, 'LEAF', 'ACTIVE'),
(@book_id, '22021002', '应付账款-备付金-商户账户', 0, 'LIABILITY', 'CREDIT', 1, 'LEAF', 'ACTIVE');

INSERT INTO acc_customer_account (account_no, account_name, book_id, subject_id, customer_type, owner_id, currency, status)
SELECT 'ACC_MERCHANT_01', '商户待结算账户', @book_id, s.id, 'MERCHANT', 1, 'CNY', 'ACTIVE'
FROM acct_subject s WHERE s.book_id = @book_id AND s.subject_code = '22021002';
SET @acc_id2 = LAST_INSERT_ID();
INSERT INTO acc_customer_balance (customer_account_id, available_balance, frozen_balance)
VALUES (@acc_id2, 0, 0);

INSERT INTO acc_customer_account (account_no, account_name, book_id, subject_id, customer_type, owner_id, currency, status)
SELECT 'ACC_USER_01', '演示用户钱包', @book_id, s.id, 'USER', NULL, 'CNY', 'ACTIVE'
FROM acct_subject s WHERE s.book_id = @book_id AND s.subject_code = '22021001';
SET @acc_user_id = LAST_INSERT_ID();
INSERT INTO acc_customer_balance (customer_account_id, available_balance, frozen_balance)
VALUES (@acc_user_id, 10000.00, 0);

-- ----- from data-pay-channel.sql -----
INSERT INTO chn_channel (channel_code, channel_name, channel_type, adapter_bean, status) VALUES
('BALANCE', '余额支付', 'INTERNAL', 'balanceChannelAdapter', 'ACTIVE'),
('MOCK', '外部通道模拟', 'ONLINE', 'mockChannelAdapter', 'ACTIVE'),
('ALIPAY', '外部-支付宝', 'ONLINE', 'alipayChannelAdapter', 'INACTIVE'),
('WECHAT', '外部-微信', 'ONLINE', 'wechatChannelAdapter', 'INACTIVE');

INSERT INTO chn_merchant_channel (merchant_id, channel_code, mch_id, app_id, config_json, status) VALUES
(1, 'BALANCE', 'PLATFORM', 'NPAY', '{"type":"internal"}', 'ACTIVE'),
(1, 'MOCK', 'MOCK_MCH_001', 'MOCK_APP_001', '{"secret":"mock-secret","fundSource":"EXTERNAL"}', 'ACTIVE');

-- ----- from data-accounting-ruleengine.sql -----
-- 支付宝类记账规则引擎种子数据

SET @book_id = (SELECT id FROM acct_book WHERE book_code = 'DEFAULT' LIMIT 1);

INSERT IGNORE INTO ops_scene_code (scene_code, scene_name, biz_type, status) VALUES
('TOPUP', '充值', 'PAY', 'ACTIVE');

INSERT INTO acct_subject (book_id, subject_code, subject_name, parent_id, subject_type, balance_dir, level_num, is_leaf, status)
SELECT @book_id, '11222004', '应收账款-渠道-招行快捷', 0, 'ASSET', 'DEBIT', 1, 'LEAF', 'ACTIVE'
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM acct_subject WHERE book_id = @book_id AND subject_code = '11222004');

-- ========== 模板：余额支付 ==========
INSERT INTO acct_accounting_template (book_id, template_code, template_name, status)
SELECT @book_id, 'TPL_BALANCE_PAY', '余额支付-用户扣款商户入账', 'ACTIVE'
FROM DUAL WHERE NOT EXISTS (
    SELECT 1 FROM acct_accounting_template WHERE book_id = @book_id AND template_code = 'TPL_BALANCE_PAY'
);
SET @tpl_balance = (SELECT id FROM acct_accounting_template WHERE book_id = @book_id AND template_code = 'TPL_BALANCE_PAY');

INSERT INTO acct_accounting_template_line (template_id, line_no, dc_flag, account_role, subject_role, amount_expr, condition_expr)
SELECT @tpl_balance, 1, 'DEBIT', 'PAYER', 'GL_PAYABLE_USER', 'FULL', NULL
FROM DUAL WHERE @tpl_balance IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM acct_accounting_template_line WHERE template_id = @tpl_balance AND line_no = 1
);
INSERT INTO acct_accounting_template_line (template_id, line_no, dc_flag, account_role, subject_role, amount_expr, condition_expr)
SELECT @tpl_balance, 2, 'CREDIT', 'PAYEE', 'GL_MERCHANT_SETTLEMENT', 'FULL', NULL
FROM DUAL WHERE @tpl_balance IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM acct_accounting_template_line WHERE template_id = @tpl_balance AND line_no = 2
);

-- ========== 模板：招行充值 ==========
INSERT INTO acct_accounting_template (book_id, template_code, template_name, status)
SELECT @book_id, 'TPL_TOPUP_CMB', '招行快捷充值-渠道应收/用户托管', 'ACTIVE'
FROM DUAL WHERE NOT EXISTS (
    SELECT 1 FROM acct_accounting_template WHERE book_id = @book_id AND template_code = 'TPL_TOPUP_CMB'
);
SET @tpl_topup = (SELECT id FROM acct_accounting_template WHERE book_id = @book_id AND template_code = 'TPL_TOPUP_CMB');

INSERT INTO acct_accounting_template_line (template_id, line_no, dc_flag, account_role, subject_role, amount_expr, condition_expr)
SELECT @tpl_topup, 1, 'DEBIT', 'CHANNEL_RECEIVABLE', 'GL_CHANNEL_RECEIVABLE', 'FULL', NULL
FROM DUAL WHERE @tpl_topup IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM acct_accounting_template_line WHERE template_id = @tpl_topup AND line_no = 1
);
INSERT INTO acct_accounting_template_line (template_id, line_no, dc_flag, account_role, subject_role, amount_expr, condition_expr)
SELECT @tpl_topup, 2, 'CREDIT', 'PAYER', 'GL_PAYABLE_ESCROW', 'FULL', NULL
FROM DUAL WHERE @tpl_topup IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM acct_accounting_template_line WHERE template_id = @tpl_topup AND line_no = 2
);

-- ========== 模板：余额支付含手续费 ==========
INSERT INTO acct_accounting_template (book_id, template_code, template_name, status)
SELECT @book_id, 'TPL_BALANCE_PAY_FEE', '余额支付-含平台手续费', 'ACTIVE'
FROM DUAL WHERE NOT EXISTS (
    SELECT 1 FROM acct_accounting_template WHERE book_id = @book_id AND template_code = 'TPL_BALANCE_PAY_FEE'
);
SET @tpl_fee = (SELECT id FROM acct_accounting_template WHERE book_id = @book_id AND template_code = 'TPL_BALANCE_PAY_FEE');

INSERT INTO acct_accounting_template_line (template_id, line_no, dc_flag, account_role, subject_role, amount_expr, condition_expr)
SELECT @tpl_fee, 1, 'DEBIT', 'PAYER', 'GL_PAYABLE_USER', 'FULL', NULL
FROM DUAL WHERE @tpl_fee IS NOT NULL AND NOT EXISTS (SELECT 1 FROM acct_accounting_template_line WHERE template_id = @tpl_fee AND line_no = 1);
INSERT INTO acct_accounting_template_line (template_id, line_no, dc_flag, account_role, subject_role, amount_expr, condition_expr)
SELECT @tpl_fee, 2, 'CREDIT', 'PAYEE', 'GL_MERCHANT_SETTLEMENT', 'PRINCIPAL', NULL
FROM DUAL WHERE @tpl_fee IS NOT NULL AND NOT EXISTS (SELECT 1 FROM acct_accounting_template_line WHERE template_id = @tpl_fee AND line_no = 2);
INSERT INTO acct_accounting_template_line (template_id, line_no, dc_flag, account_role, subject_role, amount_expr, condition_expr)
SELECT @tpl_fee, 3, 'CREDIT', 'FEE_INCOME_PLATFORM', 'GL_FEE_INCOME', 'FEE', NULL
FROM DUAL WHERE @tpl_fee IS NOT NULL AND NOT EXISTS (SELECT 1 FROM acct_accounting_template_line WHERE template_id = @tpl_fee AND line_no = 3);

-- ========== 记账规则 ==========
INSERT INTO acct_accounting_rule (book_id, rule_code, rule_name, scene_code, event_code, channel_code, fund_source, template_id, posting_mode, posting_trigger, posting_trigger_direction, priority, status)
SELECT @book_id, 'RULE_BALANCE_PAY', '余额支付成功', 'BALANCE_PAY', 'PAY_SUCCESS', NULL, 'BALANCE', @tpl_balance, 'REALTIME', 'BIZ_ONCE', 'CREDIT', 10, 'ACTIVE'
FROM DUAL WHERE @tpl_balance IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM acct_accounting_rule WHERE book_id = @book_id AND rule_code = 'RULE_BALANCE_PAY'
);

INSERT INTO acct_accounting_rule (book_id, rule_code, rule_name, scene_code, event_code, channel_code, fund_source, template_id, posting_mode, posting_trigger, posting_trigger_direction, priority, status)
SELECT @book_id, 'RULE_TOPUP_CMB', '招行充值成功', 'TOPUP', 'PAY_SUCCESS', 'CMB', 'EXTERNAL', @tpl_topup, 'REALTIME', 'BIZ_ONCE', 'CREDIT', 10, 'ACTIVE'
FROM DUAL WHERE @tpl_topup IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM acct_accounting_rule WHERE book_id = @book_id AND rule_code = 'RULE_TOPUP_CMB'
);

INSERT INTO acct_accounting_rule (book_id, rule_code, rule_name, scene_code, event_code, channel_code, fund_source, template_id, posting_mode, posting_trigger, posting_trigger_direction, priority, status)
SELECT @book_id, 'RULE_TOPUP_DEFAULT', '充值默认规则', 'TOPUP', 'PAY_SUCCESS', NULL, NULL, @tpl_topup, 'REALTIME', 'BIZ_ONCE', 'CREDIT', 100, 'ACTIVE'
FROM DUAL WHERE @tpl_topup IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM acct_accounting_rule WHERE book_id = @book_id AND rule_code = 'RULE_TOPUP_DEFAULT'
);

INSERT INTO acct_accounting_rule (book_id, rule_code, rule_name, scene_code, event_code, channel_code, fund_source, template_id, posting_mode, posting_trigger, posting_trigger_direction, priority, status)
SELECT @book_id, 'RULE_BALANCE_PAY_FEE', '余额支付含手续费', 'BALANCE_PAY', 'PAY_SUCCESS', NULL, 'BALANCE', @tpl_fee, 'REALTIME', 'BIZ_ONCE', 'CREDIT', 5, 'ACTIVE'
FROM DUAL WHERE @tpl_fee IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM acct_accounting_rule WHERE book_id = @book_id AND rule_code = 'RULE_BALANCE_PAY_FEE'
);

-- ========== 角色账户注册（平台/渠道） ==========
INSERT INTO acct_role_account_registry (book_id, account_role, channel_code, internal_account_id, account_no, status)
SELECT @book_id, 'PLATFORM_ESCROW', NULL, a.id, a.account_no, 'ACTIVE'
FROM acc_internal_account a WHERE a.book_id = @book_id AND a.account_no = 'ACC_PLATFORM_01'
  AND NOT EXISTS (
    SELECT 1 FROM acct_role_account_registry WHERE book_id = @book_id AND account_role = 'PLATFORM_ESCROW' AND channel_code IS NULL
);

INSERT INTO acct_role_account_registry (book_id, account_role, channel_code, internal_account_id, account_no, status)
SELECT @book_id, 'CHANNEL_RECEIVABLE', 'CMB', a.id, a.account_no, 'ACTIVE'
FROM acc_internal_account a WHERE a.book_id = @book_id AND a.account_no = 'ACC_PLATFORM_01'
  AND NOT EXISTS (
    SELECT 1 FROM acct_role_account_registry WHERE book_id = @book_id AND account_role = 'CHANNEL_RECEIVABLE' AND channel_code = 'CMB'
);

INSERT INTO acct_role_account_registry (book_id, account_role, channel_code, internal_account_id, account_no, status)
SELECT @book_id, 'FEE_INCOME_PLATFORM', NULL, a.id, a.account_no, 'ACTIVE'
FROM acc_internal_account a WHERE a.book_id = @book_id AND a.account_no = 'ACC_PLATFORM_01'
  AND NOT EXISTS (
    SELECT 1 FROM acct_role_account_registry WHERE book_id = @book_id AND account_role = 'FEE_INCOME_PLATFORM' AND channel_code IS NULL
);

-- ========== 科目角色映射 ==========
INSERT INTO acct_subject_role_mapping (book_id, subject_role, scene_code, channel_code, subject_id, priority, status)
SELECT @book_id, 'GL_CHANNEL_RECEIVABLE', 'TOPUP', 'CMB', s.id, 10, 'ACTIVE'
FROM acct_subject s WHERE s.book_id = @book_id AND s.subject_code = '11222004'
  AND NOT EXISTS (
    SELECT 1 FROM acct_subject_role_mapping WHERE book_id = @book_id AND subject_role = 'GL_CHANNEL_RECEIVABLE' AND channel_code = 'CMB'
);

INSERT INTO acct_subject_role_mapping (book_id, subject_role, scene_code, channel_code, subject_id, priority, status)
SELECT @book_id, 'GL_PAYABLE_ESCROW', 'TOPUP', NULL, s.id, 10, 'ACTIVE'
FROM acct_subject s WHERE s.book_id = @book_id AND s.subject_code = '22021001'
  AND NOT EXISTS (
    SELECT 1 FROM acct_subject_role_mapping WHERE book_id = @book_id AND subject_role = 'GL_PAYABLE_ESCROW'
);

INSERT INTO acct_subject_role_mapping (book_id, subject_role, scene_code, channel_code, subject_id, priority, status)
SELECT @book_id, 'GL_PAYABLE_USER', 'BALANCE_PAY', NULL, s.id, 10, 'ACTIVE'
FROM acct_subject s WHERE s.book_id = @book_id AND s.subject_code = '22021001'
  AND NOT EXISTS (
    SELECT 1 FROM acct_subject_role_mapping WHERE book_id = @book_id AND subject_role = 'GL_PAYABLE_USER'
);

INSERT INTO acct_subject_role_mapping (book_id, subject_role, scene_code, channel_code, subject_id, priority, status)
SELECT @book_id, 'GL_MERCHANT_SETTLEMENT', 'BALANCE_PAY', NULL, s.id, 10, 'ACTIVE'
FROM acct_subject s WHERE s.book_id = @book_id AND s.subject_code = '1002'
  AND NOT EXISTS (
    SELECT 1 FROM acct_subject_role_mapping WHERE book_id = @book_id AND subject_role = 'GL_MERCHANT_SETTLEMENT'
);

INSERT INTO acct_subject_role_mapping (book_id, subject_role, scene_code, channel_code, subject_id, priority, status)
SELECT @book_id, 'GL_FEE_INCOME', NULL, NULL, s.id, 10, 'ACTIVE'
FROM acct_subject s WHERE s.book_id = @book_id AND s.subject_code = '6001'
  AND NOT EXISTS (
    SELECT 1 FROM acct_subject_role_mapping WHERE book_id = @book_id AND subject_role = 'GL_FEE_INCOME'
);

-- ========== 模板：入款 / 出款（单边 PER_FLOW） ==========
INSERT INTO acct_accounting_template (book_id, template_code, template_name, status)
SELECT @book_id, 'TPL_PAY_IN', '入款-银行存款/收入', 'ACTIVE'
FROM DUAL WHERE NOT EXISTS (
    SELECT 1 FROM acct_accounting_template WHERE book_id = @book_id AND template_code = 'TPL_PAY_IN'
);
SET @tpl_pay_in = (SELECT id FROM acct_accounting_template WHERE book_id = @book_id AND template_code = 'TPL_PAY_IN');

INSERT INTO acct_accounting_template_line (template_id, line_no, dc_flag, account_role, subject_role, amount_expr, condition_expr)
SELECT @tpl_pay_in, 1, 'DEBIT', 'CHANNEL_RECEIVABLE', 'GL_MERCHANT_SETTLEMENT', 'FULL', NULL
FROM DUAL WHERE @tpl_pay_in IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM acct_accounting_template_line WHERE template_id = @tpl_pay_in AND line_no = 1
);
INSERT INTO acct_accounting_template_line (template_id, line_no, dc_flag, account_role, subject_role, amount_expr, condition_expr)
SELECT @tpl_pay_in, 2, 'CREDIT', 'CURRENT_ACCOUNT', 'GL_FEE_INCOME', 'FULL', NULL
FROM DUAL WHERE @tpl_pay_in IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM acct_accounting_template_line WHERE template_id = @tpl_pay_in AND line_no = 2
);

INSERT INTO acct_accounting_rule (book_id, rule_code, rule_name, scene_code, event_code, template_id, posting_mode, posting_trigger, posting_trigger_direction, priority, status)
SELECT @book_id, 'RULE_PAY_IN', '入款', 'PAY_IN', 'PAY_SUCCESS', @tpl_pay_in, 'REALTIME', 'PER_FLOW', 'CREDIT', 10, 'ACTIVE'
FROM DUAL WHERE @tpl_pay_in IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM acct_accounting_rule WHERE book_id = @book_id AND rule_code = 'RULE_PAY_IN'
);

INSERT INTO acct_accounting_template (book_id, template_code, template_name, status)
SELECT @book_id, 'TPL_PAY_OUT', '出款-费用/银行存款', 'ACTIVE'
FROM DUAL WHERE NOT EXISTS (
    SELECT 1 FROM acct_accounting_template WHERE book_id = @book_id AND template_code = 'TPL_PAY_OUT'
);
SET @tpl_pay_out = (SELECT id FROM acct_accounting_template WHERE book_id = @book_id AND template_code = 'TPL_PAY_OUT');

INSERT INTO acct_accounting_template_line (template_id, line_no, dc_flag, account_role, subject_role, amount_expr, condition_expr)
SELECT @tpl_pay_out, 1, 'DEBIT', 'CURRENT_ACCOUNT', 'GL_FEE_INCOME', 'FULL', NULL
FROM DUAL WHERE @tpl_pay_out IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM acct_accounting_template_line WHERE template_id = @tpl_pay_out AND line_no = 1
);
INSERT INTO acct_accounting_template_line (template_id, line_no, dc_flag, account_role, subject_role, amount_expr, condition_expr)
SELECT @tpl_pay_out, 2, 'CREDIT', 'PLATFORM_ESCROW', 'GL_MERCHANT_SETTLEMENT', 'FULL', NULL
FROM DUAL WHERE @tpl_pay_out IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM acct_accounting_template_line WHERE template_id = @tpl_pay_out AND line_no = 2
);

INSERT INTO acct_accounting_rule (book_id, rule_code, rule_name, scene_code, event_code, template_id, posting_mode, posting_trigger, posting_trigger_direction, priority, status)
SELECT @book_id, 'RULE_PAY_OUT', '出款', 'PAY_OUT', 'PAY_SUCCESS', @tpl_pay_out, 'BUFFERED', 'PER_FLOW', 'DEBIT', 10, 'ACTIVE'
FROM DUAL WHERE @tpl_pay_out IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM acct_accounting_rule WHERE book_id = @book_id AND rule_code = 'RULE_PAY_OUT'
);

-- ----- from data-merchant-agreement.sql -----
-- 商户协议演示数据（默认商户 id=1）
SET @merchant_id = 1;
SET @book_id = 1;

-- 合作协议
INSERT INTO ops_merchant_agreement (
    merchant_id, book_id, agreement_no, agreement_type, agreement_name, version, is_template, status,
    effective_date, expire_date, signed_at, auto_renew, renew_notice_days, remark
) VALUES (
    @merchant_id, @book_id, 'COOP-2026-001', 'COOPERATION', 'NPay收单及结算服务合作协议', '1.0', 'N', 'ACTIVE',
    '2026-01-01', '2027-12-31', '2026-01-01 10:00:00', 'Y', 30,
    '参考支付宝《收单及结算服务协议》框架'
);
SET @coop_agreement_id = LAST_INSERT_ID();

INSERT INTO ops_merchant_agreement_term (agreement_id, term_category, term_code, term_title, term_content, sort_no) VALUES
(@coop_agreement_id, 'SERVICE', 'SVC_SCOPE', '服务范围',
 '平台向商户提供支付收单、资金结算、对账查询、退款处理及配套技术服务。商户应合法经营并保证交易真实性。', 10),
(@coop_agreement_id, 'COMPLIANCE', 'KYC_AML', '资质与合规',
 '商户须提交营业执照、法人身份信息、结算账户等入驻材料，并持续满足反洗钱及实名制管理要求。', 20),
(@coop_agreement_id, 'SETTLEMENT', 'SETTLE_CYCLE', '结算周期',
 '默认采用 T+1 结算模式，遇法定节假日顺延。平台有权根据风控评级调整结算周期并提前通知。', 30),
(@coop_agreement_id, 'FEE', 'TRANS_FEE', '交易手续费',
 '收单交易按协议费率计费，费率以分账协议及平台公示为准。优惠费率期满自动恢复标准费率。', 40),
(@coop_agreement_id, 'LIABILITY', 'RISK_RESP', '风险责任',
 '因商户违规经营、虚假交易、套现等导致的损失由商户承担；平台有权暂停结算并追偿。', 50),
(@coop_agreement_id, 'DISPUTE', 'DISPUTE', '争议解决',
 '协商不成的，提交平台所在地有管辖权的人民法院诉讼解决。', 60);

-- 分账协议
INSERT INTO ops_merchant_agreement (
    merchant_id, book_id, agreement_no, agreement_type, agreement_name, version, is_template, status,
    effective_date, expire_date, signed_at, auto_renew, renew_notice_days, parent_agreement_id, remark
) VALUES (
    @merchant_id, @book_id, 'SPLIT-2026-001', 'PROFIT_SHARING', 'NPay分账及提现服务协议', '1.0', 'N', 'ACTIVE',
    '2026-01-01', '2027-12-31', '2026-01-01 10:00:00', 'Y', 30, @coop_agreement_id,
    '参考支付宝分账产品条款及提现收费规则'
);
SET @split_agreement_id = LAST_INSERT_ID();

INSERT INTO ops_merchant_agreement_term (agreement_id, term_category, term_code, term_title, term_content, sort_no) VALUES
(@split_agreement_id, 'SPLIT', 'SPLIT_SCOPE', '分账适用范围',
 '商户可将合法交易资金按约定比例分账至合作方账户。分账对象须完成平台入驻及账户绑定。', 10),
(@split_agreement_id, 'SPLIT', 'SPLIT_LIMIT', '分账比例限制',
 '单笔订单累计分账比例不超过30%（可配置）。超出部分平台有权拒绝执行。', 20),
(@split_agreement_id, 'SPLIT', 'SPLIT_VALID', '分账时效',
 '支付成功后180天内可发起分账请求，逾期自动关闭分账能力。', 30),
(@split_agreement_id, 'FEE', 'PLATFORM_FEE', '平台技术服务费',
 '平台按交易金额收取技术服务费，费率以分账协议参数为准，从可分账资金中优先扣除。', 40),
(@split_agreement_id, 'WITHDRAW', 'WITHDRAW_RULE', '提现规则',
 '商户可将可用余额提现至绑定对公账户。提现须满足实名、绑卡及风控校验。', 50),
(@split_agreement_id, 'WITHDRAW', 'WITHDRAW_FEE', '提现手续费',
 '提现按「费率+固定费用」模式计费，设有最低/最高收费及每月免费笔数，详见提现手续费配置。', 60),
(@split_agreement_id, 'REFUND', 'REFUND_SPLIT', '退款与分账回退',
 '发生退款时，已分账资金按原路回退；手续费退返政策按 BY_AGREEMENT 执行。', 70);

INSERT INTO ops_merchant_split_agreement (
    agreement_id, merchant_id, max_split_ratio, platform_service_rate, channel_fee_rate,
    split_settle_mode, split_settle_cycle, split_valid_days, min_split_amount,
    allow_cross_merchant, refund_fee_policy
) VALUES (
    @split_agreement_id, @merchant_id, 0.300000, 0.006000, 0.002000,
    'DELAYED', 'T1', 180, 0.01, 'N', 'BY_AGREEMENT'
);

INSERT INTO ops_merchant_withdraw_fee (
    agreement_id, merchant_id, fee_charge_mode, fee_rate, fee_fixed, min_fee, max_fee,
    free_withdraw_count_monthly, withdraw_min_amount, withdraw_max_single, withdraw_max_daily,
    withdraw_arrival, fee_bearer
) VALUES (
    @split_agreement_id, @merchant_id, 'PERCENT_PLUS_FIXED', 0.001000, 1.00, 0.10, 25.00,
    3, 1.00, 500000.00, 1000000.00, 'T1', 'MERCHANT'
);

-- ----- from data-contract.sql -----
-- 合同模块演示数据（依赖 data.sql 中 book_id=1、merchant M001）

INSERT INTO ops_contract (
    book_id, contract_type, contract_no, contract_name, merchant_id,
    contract_content, params, status, ext, effective_date
) VALUES (
    1,
    'PLATFORM_MERCHANT',
    'CT-M001-2026-001',
    '平台-商户分账合作协议',
    1,
    '甲方（平台）与乙方（商户 #merchantName:演示商户#）签订本协议。\n\n一、分账比例：乙方交易分账比例为 #splitRatio:10%#。\n二、结算周期：#settleCycle:T1#。\n三、平台技术服务费率：#platformFeeRate:0.6%#。\n四、协议有效期自 #effectiveDate:2026-01-01# 起。',
    '{"merchantName":"演示商户","splitRatio":"12%","settleCycle":"T1","platformFeeRate":"0.6%","effectiveDate":"2026-01-01"}',
    'ACTIVE',
    '{"source":"demo","bizLine":"profit-sharing"}',
    '2026-01-01'
);

INSERT INTO ops_contract (
    book_id, contract_type, contract_no, contract_name, customer_id,
    contract_content, params, status, ext, effective_date
) VALUES (
    1,
    'PLATFORM_CUSTOMER',
    'CT-CUST-2026-001',
    '平台-用户服务协议',
    NULL,
    '欢迎使用 #platformName:NPAY# 服务。\n\n您的账户等级为 #userLevel:普通用户#，单日限额 #dailyLimit:50000# 元。',
    '{"platformName":"NPAY","userLevel":"普通用户","dailyLimit":"50000"}',
    'DRAFT',
    '{"channel":"APP"}',
    '2026-01-01'
);

-- ----- from data-demo-account.sql -----
-- 演示账户种子（幂等：按 account_no 不存在时插入）
INSERT INTO demo_account (account_no, balance, frozen_balance, status)
SELECT 'DEMO0000000001', 10000.00, 0.00, 'ACTIVE'
WHERE NOT EXISTS (SELECT 1 FROM demo_account WHERE account_no = 'DEMO0000000001');

INSERT INTO demo_account (account_no, balance, frozen_balance, status)
SELECT 'DEMO0000000002', 5000.00, 0.00, 'ACTIVE'
WHERE NOT EXISTS (SELECT 1 FROM demo_account WHERE account_no = 'DEMO0000000002');

-- ----- from data-didi-finance.sql -----
-- 滴滴金融账套 + 支付宝风格协议模板 + 演示商家
-- 依赖 schema-merchant-agreement.sql 已执行


-- 账套：滴滴金融
INSERT INTO acct_book (book_code, book_name, currency, fiscal_year, status)
SELECT 'DIDI_FIN', '滴滴金融', 'CNY', 2026, 'ACTIVE'
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM acct_book WHERE book_code = 'DIDI_FIN');
SET @didi_book_id = (SELECT id FROM acct_book WHERE book_code = 'DIDI_FIN' LIMIT 1);

INSERT INTO acct_period (book_id, period_year, period_month, start_date, end_date, status)
SELECT @didi_book_id, 2026, m, CONCAT('2026-', LPAD(m, 2, '0'), '-01'),
       LAST_DAY(CONCAT('2026-', LPAD(m, 2, '0'), '-01')), 'OPEN'
FROM (SELECT 1 AS m UNION SELECT 2 UNION SELECT 3) months
WHERE NOT EXISTS (SELECT 1 FROM acct_period WHERE book_id = @didi_book_id AND period_year = 2026 AND period_month = 1);

INSERT INTO acct_subject (book_id, subject_code, subject_name, parent_id, subject_type, balance_dir, level_num, is_leaf, status)
SELECT @didi_book_id, '22021002', '应付账款-备付金-商户账户', 0, 'LIABILITY', 'CREDIT', 1, 'LEAF', 'ACTIVE'
FROM DUAL WHERE NOT EXISTS (
    SELECT 1 FROM acct_subject WHERE book_id = @didi_book_id AND subject_code = '22021002'
);

-- 演示商家
INSERT INTO ops_merchant (merchant_code, merchant_name, book_id, status)
SELECT 'DIDI_M001', '滴滴出行合作商户', @didi_book_id, 'ACTIVE'
FROM DUAL WHERE NOT EXISTS (SELECT 1 FROM ops_merchant WHERE merchant_code = 'DIDI_M001');
SET @didi_merchant_id = (SELECT id FROM ops_merchant WHERE merchant_code = 'DIDI_M001' LIMIT 1);

INSERT INTO acc_customer_account (account_no, account_name, book_id, subject_id, customer_type, owner_id, currency, status)
SELECT 'ACC_DIDI_M001', '滴滴金融-商户待结算户', @didi_book_id, s.id, 'MERCHANT', @didi_merchant_id, 'CNY', 'ACTIVE'
FROM acct_subject s
WHERE s.book_id = @didi_book_id AND s.subject_code = '22021002'
  AND NOT EXISTS (SELECT 1 FROM acc_customer_account WHERE account_no = 'ACC_DIDI_M001');
SET @didi_acc_id = (SELECT id FROM acc_customer_account WHERE account_no = 'ACC_DIDI_M001' LIMIT 1);

INSERT INTO acc_customer_balance (customer_account_id, available_balance, frozen_balance)
SELECT @didi_acc_id, 50000.00, 0
FROM DUAL WHERE @didi_acc_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM acc_customer_balance WHERE customer_account_id = @didi_acc_id);

-- ========== 账套标准协议模板（参考支付宝商家入驻） ==========

INSERT INTO ops_merchant_agreement (
    merchant_id, book_id, agreement_no, agreement_type, agreement_name, version, is_template, status,
    effective_date, expire_date, signed_at, auto_renew, renew_notice_days, remark
)
SELECT NULL, @didi_book_id, 'TPL-COOP-ALIPAY-V1', 'COOPERATION',
       '滴滴金融·收单及结算服务合作协议（标准模板）', '1.0', 'Y', 'ACTIVE',
       '2026-01-01', NULL, '2026-01-01 00:00:00', 'Y', 30,
       '参考支付宝《收单及结算服务协议》，适用于滴滴金融账套入驻商家'
FROM DUAL WHERE NOT EXISTS (
    SELECT 1 FROM ops_merchant_agreement WHERE book_id = @didi_book_id AND agreement_no = 'TPL-COOP-ALIPAY-V1'
);
SET @tpl_coop_id = (SELECT id FROM ops_merchant_agreement WHERE agreement_no = 'TPL-COOP-ALIPAY-V1' LIMIT 1);

INSERT INTO ops_merchant_agreement_term (agreement_id, term_category, term_code, term_title, term_content, sort_no)
SELECT @tpl_coop_id, t.term_category, t.term_code, t.term_title, t.term_content, t.sort_no
FROM (
    SELECT 'SERVICE' AS term_category, 'ALIPAY_SVC' AS term_code, '服务内容与授权' AS term_title,
           '平台向商家提供支付收单、资金结算、交易查询、退款、对账及技术接口服务。商家授权平台按本协议及附属规则处理交易资金。' AS term_content, 10 AS sort_no
    UNION ALL SELECT 'COMPLIANCE', 'ALIPAY_KYC', '商家资质与信息真实性',
           '商家应提供真实有效的营业执照、行业许可、法人及受益所有人信息，并配合平台完成实名制与反洗钱审查。信息变更须5个工作日内更新。', 20
    UNION ALL SELECT 'SETTLEMENT', 'ALIPAY_SETTLE', '结算规则',
           '默认T+1日结算至商家绑定对公账户；平台可根据交易风险对商家实施T+7等延长结算。结算金额=交易金额-手续费-退款-冻结。', 30
    UNION ALL SELECT 'FEE', 'ALIPAY_FEE', '收费规则',
           '交易手续费、分账服务费、提现手续费以《分账及提现服务协议》及平台公示费率为准。平台有权调整费率并提前7日通知。', 40
    UNION ALL SELECT 'LIABILITY', 'ALIPAY_RISK', '违规与风险处置',
           '禁止虚假交易、套现、洗钱等违规行为。平台有权延迟结算、冻结资金、终止服务并追究法律责任。', 50
    UNION ALL SELECT 'DISPUTE', 'ALIPAY_DISPUTE', '法律适用与争议',
           '本协议适用中华人民共和国法律。争议协商不成的，由平台运营主体所在地人民法院管辖。', 60
) t
WHERE @tpl_coop_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM ops_merchant_agreement_term WHERE agreement_id = @tpl_coop_id LIMIT 1);

INSERT INTO ops_merchant_agreement (
    merchant_id, book_id, agreement_no, agreement_type, agreement_name, version, is_template, status,
    effective_date, expire_date, signed_at, auto_renew, renew_notice_days, parent_agreement_id, remark
)
SELECT NULL, @didi_book_id, 'TPL-SPLIT-ALIPAY-V1', 'PROFIT_SHARING',
       '滴滴金融·分账及提现服务协议（标准模板）', '1.0', 'Y', 'ACTIVE',
       '2026-01-01', NULL, '2026-01-01 00:00:00', 'Y', 30, @tpl_coop_id,
       '参考支付宝分账产品协议，含分账比例限制与提现手续费规则'
FROM DUAL WHERE NOT EXISTS (
    SELECT 1 FROM ops_merchant_agreement WHERE book_id = @didi_book_id AND agreement_no = 'TPL-SPLIT-ALIPAY-V1'
);
SET @tpl_split_id = (SELECT id FROM ops_merchant_agreement WHERE agreement_no = 'TPL-SPLIT-ALIPAY-V1' LIMIT 1);

INSERT INTO ops_merchant_agreement_term (agreement_id, term_category, term_code, term_title, term_content, sort_no)
SELECT @tpl_split_id, t.term_category, t.term_code, t.term_title, t.term_content, t.sort_no
FROM (
    SELECT 'SPLIT' AS term_category, 'ALIPAY_SPLIT_DEF' AS term_code, '分账定义' AS term_title,
           '分账指将单笔交易资金按约定比例分配至一个或多个接收方账户。接收方须为平台注册合格主体。' AS term_content, 10 AS sort_no
    UNION ALL SELECT 'SPLIT', 'ALIPAY_SPLIT_CAP', '分账比例上限',
           '单笔订单向所有分账方累计分账比例不超过30%（滴滴金融账套可配置）。超额请求将被拒绝。', 20
    UNION ALL SELECT 'SPLIT', 'ALIPAY_SPLIT_TIME', '分账时效',
           '支付成功后180天内可发起分账；超期未分账金额自动解冻至商家可用余额。', 30
    UNION ALL SELECT 'FEE', 'ALIPAY_PLATFORM_FEE', '技术服务费',
           '平台按交易金额收取基础技术服务费（默认0.6%），优先从可分账资金或商家结算款中扣除。', 40
    UNION ALL SELECT 'WITHDRAW', 'ALIPAY_WITHDRAW', '提现服务',
           '商家可将可用余额提现至对公结算账户，须完成绑卡验证。单笔/单日限额见提现手续费配置。', 50
    UNION ALL SELECT 'WITHDRAW', 'ALIPAY_WITHDRAW_FEE', '提现手续费',
           '提现收费=交易金额×费率+固定费用，设有最低/最高收费；每月享有免费提现笔数。', 60
    UNION ALL SELECT 'REFUND', 'ALIPAY_REFUND', '退款与分账回退',
           '订单退款时，已分账资金按原路退回；手续费退返遵循 BY_AGREEMENT 政策。', 70
) t
WHERE @tpl_split_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM ops_merchant_agreement_term WHERE agreement_id = @tpl_split_id LIMIT 1);

INSERT INTO ops_merchant_split_agreement (
    agreement_id, merchant_id, max_split_ratio, platform_service_rate, channel_fee_rate,
    split_settle_mode, split_settle_cycle, split_valid_days, min_split_amount,
    allow_cross_merchant, refund_fee_policy
)
SELECT @tpl_split_id, NULL, 0.300000, 0.006000, 0.002000,
       'DELAYED', 'T1', 180, 0.01, 'N', 'BY_AGREEMENT'
FROM DUAL WHERE @tpl_split_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM ops_merchant_split_agreement WHERE agreement_id = @tpl_split_id);

INSERT INTO ops_merchant_withdraw_fee (
    agreement_id, merchant_id, fee_charge_mode, fee_rate, fee_fixed, min_fee, max_fee,
    free_withdraw_count_monthly, withdraw_min_amount, withdraw_max_single, withdraw_max_daily,
    withdraw_arrival, fee_bearer
)
SELECT @tpl_split_id, NULL, 'PERCENT_PLUS_FIXED', 0.001000, 1.00, 0.10, 25.00,
       5, 1.00, 500000.00, 2000000.00, 'T1', 'MERCHANT'
FROM DUAL WHERE @tpl_split_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM ops_merchant_withdraw_fee WHERE agreement_id = @tpl_split_id);

-- ========== 演示商家已签协议（引用模板） ==========

INSERT INTO ops_merchant_agreement (
    merchant_id, book_id, agreement_no, agreement_type, agreement_name, version, is_template, status,
    effective_date, expire_date, signed_at, auto_renew, renew_notice_days, remark
)
SELECT @didi_merchant_id, @didi_book_id, 'DIDI-COOP-2026-001', 'COOPERATION',
       '滴滴金融·收单及结算服务合作协议', '1.0', 'N', 'ACTIVE',
       '2026-01-01', '2027-12-31', '2026-01-15 10:00:00', 'Y', 30,
       '基于账套标准模板 TPL-COOP-ALIPAY-V1 签署'
FROM DUAL WHERE @didi_merchant_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM ops_merchant_agreement WHERE merchant_id = @didi_merchant_id AND agreement_no = 'DIDI-COOP-2026-001');
SET @didi_coop_id = (SELECT id FROM ops_merchant_agreement WHERE agreement_no = 'DIDI-COOP-2026-001' LIMIT 1);

INSERT INTO ops_merchant_agreement_term (agreement_id, term_category, term_code, term_title, term_content, sort_no)
SELECT @didi_coop_id, term_category, term_code, term_title, term_content, sort_no
FROM ops_merchant_agreement_term WHERE agreement_id = @tpl_coop_id
  AND @didi_coop_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM ops_merchant_agreement_term WHERE agreement_id = @didi_coop_id LIMIT 1);

INSERT INTO ops_merchant_agreement (
    merchant_id, book_id, agreement_no, agreement_type, agreement_name, version, is_template, status,
    effective_date, expire_date, signed_at, auto_renew, renew_notice_days, parent_agreement_id, remark
)
SELECT @didi_merchant_id, @didi_book_id, 'DIDI-SPLIT-2026-001', 'PROFIT_SHARING',
       '滴滴金融·分账及提现服务协议', '1.0', 'N', 'ACTIVE',
       '2026-01-01', '2027-12-31', '2026-01-15 10:00:00', 'Y', 30, @didi_coop_id,
       '基于账套标准模板 TPL-SPLIT-ALIPAY-V1 签署'
FROM DUAL WHERE @didi_merchant_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM ops_merchant_agreement WHERE merchant_id = @didi_merchant_id AND agreement_no = 'DIDI-SPLIT-2026-001');
SET @didi_split_id = (SELECT id FROM ops_merchant_agreement WHERE agreement_no = 'DIDI-SPLIT-2026-001' LIMIT 1);

INSERT INTO ops_merchant_agreement_term (agreement_id, term_category, term_code, term_title, term_content, sort_no)
SELECT @didi_split_id, term_category, term_code, term_title, term_content, sort_no
FROM ops_merchant_agreement_term WHERE agreement_id = @tpl_split_id
  AND @didi_split_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM ops_merchant_agreement_term WHERE agreement_id = @didi_split_id LIMIT 1);

INSERT INTO ops_merchant_split_agreement (
    agreement_id, merchant_id, max_split_ratio, platform_service_rate, channel_fee_rate,
    split_settle_mode, split_settle_cycle, split_valid_days, min_split_amount,
    allow_cross_merchant, refund_fee_policy
)
SELECT @didi_split_id, @didi_merchant_id, max_split_ratio, platform_service_rate, channel_fee_rate,
       split_settle_mode, split_settle_cycle, split_valid_days, min_split_amount,
       allow_cross_merchant, refund_fee_policy
FROM ops_merchant_split_agreement WHERE agreement_id = @tpl_split_id
  AND @didi_split_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM ops_merchant_split_agreement WHERE agreement_id = @didi_split_id);

INSERT INTO ops_merchant_withdraw_fee (
    agreement_id, merchant_id, fee_charge_mode, fee_rate, fee_fixed, min_fee, max_fee,
    free_withdraw_count_monthly, withdraw_min_amount, withdraw_max_single, withdraw_max_daily,
    withdraw_arrival, fee_bearer
)
SELECT @didi_split_id, @didi_merchant_id, fee_charge_mode, fee_rate, fee_fixed, min_fee, max_fee,
       free_withdraw_count_monthly, withdraw_min_amount, withdraw_max_single, withdraw_max_daily,
       withdraw_arrival, fee_bearer
FROM ops_merchant_withdraw_fee WHERE agreement_id = @tpl_split_id
  AND @didi_split_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM ops_merchant_withdraw_fee WHERE agreement_id = @didi_split_id);

-- ========== 合同模块（ops_contract）支付宝风格模板 ==========

INSERT INTO ops_contract (
    book_id, contract_type, contract_no, contract_name, merchant_id,
    contract_content, params, status, ext, effective_date
)
SELECT @didi_book_id, 'PLATFORM_MERCHANT', 'TPL-DIDI-COOP-ALIPAY', '滴滴金融·收单及结算服务合作协议（标准模板）', NULL,
'甲方（#platformName:滴滴金融平台#）与乙方（商户 #merchantName:—#）签订本协议，参考支付宝《收单及结算服务协议》。\n\n'
'一、服务内容：#serviceScope:支付收单、资金结算、对账查询、退款处理及配套技术服务#\n'
'二、资质合规：商户须提供真实有效的营业执照及结算账户，配合反洗钱审查。\n'
'三、结算周期：默认 #settleCycle:T+1# 结算至对公账户，平台可根据风控调整。\n'
'四、交易手续费：按 #platformFeeRate:0.6%# 收取，优惠期满恢复标准费率。\n'
'五、风险责任：禁止虚假交易、套现；违规导致损失由商户承担。\n'
'六、争议解决：协商不成提交平台所在地人民法院管辖。',
'{"platformName":"滴滴金融平台","merchantName":"—","serviceScope":"支付收单、资金结算、对账查询、退款处理及配套技术服务","settleCycle":"T+1","platformFeeRate":"0.6%"}',
'ACTIVE', '{"isTemplate":true,"agreementKind":"COOPERATION","ref":"alipay-merchant-coop"}', '2026-01-01'
FROM DUAL WHERE @didi_book_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM ops_contract WHERE contract_no = 'TPL-DIDI-COOP-ALIPAY');

INSERT INTO ops_contract (
    book_id, contract_type, contract_no, contract_name, merchant_id,
    contract_content, params, status, ext, effective_date
)
SELECT @didi_book_id, 'PLATFORM_MERCHANT', 'TPL-DIDI-SPLIT-ALIPAY', '滴滴金融·分账及提现服务协议（标准模板）', NULL,
'甲方与乙方就分账及提现服务签订本协议，参考支付宝分账产品条款。\n\n'
'一、分账定义：将交易资金按约定比例分配至合作方账户，接收方须完成入驻。\n'
'二、分账上限：单笔累计分账不超过 #maxSplitRatio:30%#。\n'
'三、分账时效：支付成功后 #splitValidDays:180# 天内可发起分账。\n'
'四、平台技术服务费：#platformFeeRate:0.6%#，优先从可分账资金扣除。\n'
'五、提现规则：提现至绑定对公账户，须完成实名与绑卡校验。\n'
'六、提现手续费：费率 #withdrawFeeRate:0.1%# + 固定 #withdrawFixedFee:1元/笔#，'
'最低 #withdrawMinFee:0.1元#，最高 #withdrawMaxFee:25元/笔#，每月免费 #freeWithdrawCount:5# 笔。\n'
'七、退款回退：已分账资金原路退回，手续费退返按协议执行。',
'{"maxSplitRatio":"30%","splitValidDays":"180","platformFeeRate":"0.6%","withdrawFeeRate":"0.1%","withdrawFixedFee":"1元/笔","withdrawMinFee":"0.1元","withdrawMaxFee":"25元/笔","freeWithdrawCount":"5"}',
'ACTIVE', '{"isTemplate":true,"agreementKind":"PROFIT_SHARING","ref":"alipay-merchant-split"}', '2026-01-01'
FROM DUAL WHERE @didi_book_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM ops_contract WHERE contract_no = 'TPL-DIDI-SPLIT-ALIPAY');

INSERT INTO ops_contract (
    book_id, contract_type, contract_no, contract_name, merchant_id,
    contract_content, params, status, ext, effective_date, signed_at
)
SELECT @didi_book_id, 'PLATFORM_MERCHANT', 'DIDI-M001-COOP-2026', '滴滴金融·收单及结算服务合作协议', @didi_merchant_id,
'甲方（#platformName:滴滴金融平台#）与乙方（商户 #merchantName:滴滴出行合作商户#）签订本协议。\n\n'
'一、服务内容：#serviceScope:支付收单、资金结算、对账查询、退款处理及配套技术服务#\n'
'二、结算周期：#settleCycle:T+1#\n'
'三、交易手续费：#platformFeeRate:0.6%#\n'
'（基于账套标准模板 TPL-DIDI-COOP-ALIPAY 签署）',
'{"platformName":"滴滴金融平台","merchantName":"滴滴出行合作商户","serviceScope":"支付收单、资金结算、对账查询、退款处理及配套技术服务","settleCycle":"T+1","platformFeeRate":"0.6%"}',
'ACTIVE', '{"isTemplate":false,"agreementKind":"COOPERATION","templateRef":"TPL-DIDI-COOP-ALIPAY"}', '2026-01-01', '2026-01-15 10:00:00'
FROM DUAL WHERE @didi_merchant_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM ops_contract WHERE contract_no = 'DIDI-M001-COOP-2026');

INSERT INTO ops_contract (
    book_id, contract_type, contract_no, contract_name, merchant_id,
    contract_content, params, status, ext, effective_date, signed_at
)
SELECT @didi_book_id, 'PLATFORM_MERCHANT', 'DIDI-M001-SPLIT-2026', '滴滴金融·分账及提现服务协议', @didi_merchant_id,
'甲方与乙方（#merchantName:滴滴出行合作商户#）就分账及提现签订本协议。\n\n'
'分账上限 #maxSplitRatio:30%#；平台费率 #platformFeeRate:0.6%#。\n'
'提现手续费 #withdrawFeeRate:0.1%# + #withdrawFixedFee:1元/笔#，每月免费 #freeWithdrawCount:5# 笔。\n'
'（基于账套标准模板 TPL-DIDI-SPLIT-ALIPAY 签署）',
'{"merchantName":"滴滴出行合作商户","maxSplitRatio":"30%","platformFeeRate":"0.6%","withdrawFeeRate":"0.1%","withdrawFixedFee":"1元/笔","freeWithdrawCount":"5"}',
'ACTIVE', '{"isTemplate":false,"agreementKind":"PROFIT_SHARING","templateRef":"TPL-DIDI-SPLIT-ALIPAY"}', '2026-01-01', '2026-01-15 10:00:00'
FROM DUAL WHERE @didi_merchant_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM ops_contract WHERE contract_no = 'DIDI-M001-SPLIT-2026');

-- ----- from data-profit-sharing-tier-order-count.sql -----
-- 阶梯单量示例：月累计 0~999 笔 88%，1000~4999 笔 90%，5000+ 笔 92%
-- 依赖 npay-profit-sharing-schema 基础表；book_id=1 演示账套

INSERT INTO ps_party (id, book_id, party_code, party_name, party_type, account_bind_type, settlement_mode, status)
VALUES (901, 1, 'MERCHANT_TIER_DEMO', '阶梯单量演示商户', 'MERCHANT', 'INTERNAL', 'T1', 'ACTIVE')
ON DUPLICATE KEY UPDATE party_name = VALUES(party_name);

INSERT INTO ps_party (id, book_id, party_code, party_name, party_type, account_bind_type, settlement_mode, status)
VALUES (902, 1, 'PLATFORM_TIER_DEMO', '阶梯单量演示平台', 'PLATFORM', 'INTERNAL', 'T1', 'ACTIVE')
ON DUPLICATE KEY UPDATE party_name = VALUES(party_name);

INSERT INTO ps_rule_set (id, book_id, rule_set_code, rule_set_name, version_no, base_amount_type,
                         route_priority, rule_level, effective_from, status, published_at)
VALUES (901, 1, 'TIER_ORDER_COUNT', '月累计单量阶梯', 1, 'TXN_FULL',
        100, 'DEFAULT', '2020-01-01 00:00:00', 'PUBLISHED', NOW())
ON DUPLICATE KEY UPDATE status = 'PUBLISHED';

INSERT INTO ps_rule_route (rule_set_id, merchant_id, match_priority, status)
VALUES (901, 901, 10, 'ACTIVE');

INSERT INTO ps_rule_allocation (id, rule_set_id, seq_no, party_id, alloc_type, percent_of_remain,
                                precision_scale, precision_mode, status)
VALUES (9011, 901, 10, 901, 'TIERED', 0, 2, 'HALF_UP', 'ACTIVE')
ON DUPLICATE KEY UPDATE alloc_type = 'TIERED';

INSERT INTO ps_rule_allocation (id, rule_set_id, seq_no, party_id, alloc_type, percent_of_remain,
                                precision_scale, precision_mode, status)
VALUES (9012, 901, 99, 902, 'REMAINDER', 0, 2, 'HALF_UP', 'ACTIVE')
ON DUPLICATE KEY UPDATE alloc_type = 'REMAINDER';

DELETE FROM ps_rule_tier WHERE rule_set_id = 901;

INSERT INTO ps_rule_tier (rule_set_id, allocation_id, tier_type, amount_min, amount_max, calc_type, calc_value, seq_no, status)
VALUES
    (901, 9011, 'MONTHLY_ORDER_COUNT', 0, 999, 'PERCENT', 88.000000, 1, 'ACTIVE'),
    (901, 9011, 'MONTHLY_ORDER_COUNT', 1000, 4999, 'PERCENT', 90.000000, 2, 'ACTIVE'),
    (901, 9011, 'MONTHLY_ORDER_COUNT', 5000, NULL, 'PERCENT', 92.000000, 3, 'ACTIVE');

