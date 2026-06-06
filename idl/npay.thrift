namespace go npay

struct ApiResult {
    1: i32 code
    2: string message
    3: string data_json
}

struct PaySuccessNotifyRequest {
    1: string pay_order_no
    2: string channel_trade_no
}

struct SplitExecuteRequest {
    1: i64 book_id
    2: i64 merchant_id
    3: string biz_no
    4: string pay_order_no
    5: string amount
    6: string channel_code
    7: string idempotent_key
}

struct SplitReverseRequest {
    1: string original_split_no
    2: string refund_biz_no
    3: string refund_amount
    4: bool full_refund
    5: string idempotent_key
}

service NpayService {
    ApiResult PaySuccessNotify(1: PaySuccessNotifyRequest req)
    ApiResult ExecuteSplit(1: SplitExecuteRequest req)
    ApiResult ReverseSplit(1: SplitReverseRequest req)
    ApiResult Health(1: string ping)
}
