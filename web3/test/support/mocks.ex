# Mock definitions for PolarLedger testing.
# Each mock corresponds to a behaviour defined in the primitives.

# Finance Primitive Mocks
Mox.defmock(PolarLedger.Finance.Mock, for: PolarLedger.Finance.Contract)
Mox.defmock(PolarLedger.Finance.PaymentGatewayMock, for: PolarLedger.Contracts.PaymentGateway)
