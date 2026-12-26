package refunds

import (
	"context"

	square "github.com/square/square-go-sdk/v5"
	squareclient "github.com/square/square-go-sdk/v5/client"
)

type SquareProvider struct{ Client *squareclient.Client }

func (p SquareProvider) Payment(ctx context.Context, paymentID string) (*square.Payment, error) {
	response, err := p.Client.Payments.Get(ctx, &square.GetPaymentsRequest{PaymentID: paymentID})
	if err != nil {
		return nil, err
	}
	return response.GetPayment(), nil
}

func (p SquareProvider) Refund(ctx context.Context, request *square.RefundPaymentRequest) (*square.PaymentRefund, error) {
	response, err := p.Client.Refunds.RefundPayment(ctx, request)
	if err != nil {
		return nil, err
	}
	return response.GetRefund(), nil
}

func (p SquareProvider) GetRefund(ctx context.Context, refundID string) (*square.PaymentRefund, error) {
	response, err := p.Client.Refunds.Get(ctx, &square.GetRefundsRequest{RefundID: refundID})
	if err != nil {
		return nil, err
	}
	return response.GetRefund(), nil
}
