package models

// Period describes the interval from a subscription's start to its end.
type Period struct {
	Count int    `json:"count" validate:"gt=0"`
	Units string `json:"units" validate:"oneof=days months years"`
}

type PaymentMethod struct {
	BankName   string `json:"bankName" validate:"nonblank"`
	CardNumber string `json:"cardNumber" validate:"masked_card"`
}

type Remainder struct {
	On            bool `json:"remainderOn"`
	DaysInAdvance int  `json:"remainderDaysInAdvance"`
}

// Optional request fields use pointers so omitted values can receive defaults.
type RemainderInput struct {
	On            *bool `json:"remainderOn"`
	DaysInAdvance *int  `json:"remainderDaysInAdvance" validate:"omitnil,gte=0"`
}

// Subscription is the JSON representation returned to the client.
// SubCost is an integer number of kopecks for RUB.
type Subscription struct {
	ID                string         `json:"id,omitempty"`
	UserId            string         `json:"userId" validate:"required"`
	SubName           string         `json:"subName"`
	SubCategory       string         `json:"subCategory"`
	SubDescription    *string        `json:"subDescription"`
	SubCost           int64          `json:"subCost"`
	SubCurrency       string         `json:"subCurrency"`
	SubPeriod         Period         `json:"subPeriod"`
	SubIsTrial        bool           `json:"subIsTrial"`
	SubStartDate      string         `json:"subStartDate"`
	SubEndDate        string         `json:"subEndDate"`
	ManualActiveUntil *string        `json:"manualActiveUntil"` // Last user-confirmed active date for manual renewals.
	NextPaymentDate   *string        `json:"nextPaymentDate"`   // Calculated for autopayment; never stored.
	SubAutopayment    bool           `json:"subAutopayment"`
	SubPaymentMethod  *PaymentMethod `json:"subPaymentMethod"`
	SubProductURL     *string        `json:"subProductUrl"`
	SubRemainder      Remainder      `json:"subRemainder"`
	CreateDate        string         `json:"createDate"`
	UpdateDate        string         `json:"updateDate"`
}

// CreateSubscriptionRequest contains only fields accepted by POST /subscriptions.
type CreateSubscriptionRequest struct {
	UserId           string          `json:"userId" validate:"required"`
	SubName          string          `json:"subName" validate:"required,max=20"`
	SubCategory      *string         `json:"subCategory"`
	SubDescription   *string         `json:"subDescription" validate:"omitnil,min=1,max=100,trimmed"`
	SubCost          int64           `json:"subCost" validate:"gt=0"`
	SubCurrency      string          `json:"subCurrency" validate:"eq=RUB"`
	SubPeriod        *Period         `json:"subPeriod" validate:"required"`
	SubIsTrial       *bool           `json:"subIsTrial" validate:"required"`
	SubStartDate     string          `json:"subStartDate" validate:"required,datetime=2006-01-02"`
	SubEndDate       *string         `json:"subEndDate" validate:"omitnil,datetime=2006-01-02"`
	SubAutopayment   *bool           `json:"subAutopayment"`
	SubPaymentMethod *PaymentMethod  `json:"subPaymentMethod"`
	SubProductURL    *string         `json:"subProductUrl" validate:"omitnil,http_url"`
	SubRemainder     *RemainderInput `json:"subRemainder"`
}

// PatchSubscriptionRequest contains fields accepted by PATCH /subscriptions/{id}.
type PatchSubscriptionRequest struct {
	SubName          PatchField[string]             `json:"subName"`
	SubCategory      PatchField[string]             `json:"subCategory"`
	SubDescription   PatchField[string]             `json:"subDescription"`
	SubCost          PatchField[int64]              `json:"subCost"`
	SubCurrency      PatchField[string]             `json:"subCurrency"`
	SubPeriod        PatchField[PatchPeriod]        `json:"subPeriod"`
	SubIsTrial       PatchField[bool]               `json:"subIsTrial"`
	SubStartDate     PatchField[string]             `json:"subStartDate"`
	SubEndDate       PatchField[string]             `json:"subEndDate"`
	SubAutopayment   PatchField[bool]               `json:"subAutopayment"`
	SubPaymentMethod PatchField[PatchPaymentMethod] `json:"subPaymentMethod"`
	SubProductURL    PatchField[string]             `json:"subProductUrl"`
	SubRemainder     PatchField[PatchRemainder]     `json:"subRemainder"`
}

type PatchPeriod struct {
	Count PatchField[int]    `json:"count"`
	Units PatchField[string] `json:"units"`
}

type PatchPaymentMethod struct {
	BankName   PatchField[string] `json:"bankName"`
	CardNumber PatchField[string] `json:"cardNumber"`
}

type PatchRemainder struct {
	On            PatchField[bool] `json:"remainderOn"`
	DaysInAdvance PatchField[int]  `json:"remainderDaysInAdvance"`
}
