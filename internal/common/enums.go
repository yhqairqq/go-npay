package common

const (
	DirectionDebit  = "DEBIT"
	DirectionCredit = "CREDIT"

	FundSourceBalance  = "BALANCE"
	FundSourceExternal = "EXTERNAL"

	AccountStatusActive = "ACTIVE"

	CustomerTypeUser     = "USER"
	CustomerTypeMerchant = "MERCHANT"

	PayStatusInit    = "INIT"
	PayStatusPaying  = "PAYING"
	PayStatusSuccess = "SUCCESS"
	PayStatusFailed  = "FAILED"
	PayStatusClosed  = "CLOSED"

	TradeStatusWaitPay = "WAIT_PAY"
	TradeStatusPaying  = "PAYING"
	TradeStatusPaid    = "PAID"
	TradeStatusClosed  = "CLOSED"

	SessionStatusOpen      = "OPEN"
	SessionStatusPaying    = "PAYING"
	SessionStatusCompleted = "COMPLETED"
	SessionStatusExpired   = "EXPIRED"

	VoucherStatusDraft     = "DRAFT"
	VoucherStatusSubmitted = "SUBMITTED"
	VoucherStatusApproved  = "APPROVED"
	VoucherStatusPosted    = "POSTED"
	VoucherStatusVoid      = "VOID"
	VoucherStatusReversed  = "REVERSED"

	PostingModeRealtime  = "REALTIME"
	PostingModeBuffered  = "BUFFERED"
	BufferStatusPending  = "PENDING"
	BufferStatusProcessed = "PROCESSED"

	ChannelBalance = "BALANCE"
	ChannelMock    = "MOCK"
)
