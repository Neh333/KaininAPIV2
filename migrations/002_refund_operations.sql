-- Apply after 001_refund_requests.sql, after backup and validation in a test database.
SET XACT_ABORT ON;
BEGIN TRANSACTION;

CREATE TABLE dbo.RefundOperations (
    OperationID bigint IDENTITY(1,1) NOT NULL PRIMARY KEY,
    RequestID bigint NOT NULL,
    IdempotencyKey varchar(45) NOT NULL,
    PaymentID varchar(255) NOT NULL,
    PaymentVersionToken nvarchar(512) NOT NULL,
    Environment varchar(16) NOT NULL,
    AmountCents bigint NOT NULL,
    Status varchar(20) NOT NULL,
    SquareRefundID varchar(255) NULL,
    CreatedBy bigint NOT NULL,
    CreatedAt datetimeoffset(7) NOT NULL,
    UpdatedAt datetimeoffset(7) NOT NULL,
    CONSTRAINT FK_RefundOperations_Request FOREIGN KEY (RequestID) REFERENCES dbo.RefundRequests(RequestID),
    CONSTRAINT UQ_RefundOperations_Request UNIQUE (RequestID),
    CONSTRAINT UQ_RefundOperations_Key UNIQUE (IdempotencyKey),
    CONSTRAINT CK_RefundOperations_Amount CHECK (AmountCents > 0),
    CONSTRAINT CK_RefundOperations_Environment CHECK (Environment IN ('sandbox', 'production')),
    CONSTRAINT CK_RefundOperations_Status CHECK (Status IN ('PREPARED', 'PENDING', 'COMPLETED', 'FAILED', 'REJECTED'))
);

EXEC sys.sp_executesql N'
CREATE TRIGGER dbo.TR_RefundRequests_PreventUnresolvedClose
ON dbo.RefundRequests AFTER UPDATE AS
BEGIN
    SET NOCOUNT ON;
    IF EXISTS (
        SELECT 1 FROM inserted i
        JOIN dbo.RefundOperations r ON r.RequestID = i.RequestID
        WHERE i.Status = ''closed'' AND r.Status IN (''PREPARED'', ''PENDING'')
    )
        THROW 51001, ''An unresolved refund cannot be closed'', 1;
END;';

COMMIT TRANSACTION;
