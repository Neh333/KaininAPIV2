-- Apply once after testing in an isolated SQL Server database and backing up the target.
SET XACT_ABORT ON;

BEGIN TRY
    BEGIN TRANSACTION;

    DECLARE @OrderIDType sysname = (
        SELECT TYPE_NAME(c.user_type_id)
        FROM sys.columns AS c
        WHERE c.object_id = OBJECT_ID(N'dbo.Orders') AND c.name = N'OrderID'
    );
    IF @OrderIDType IS NULL OR @OrderIDType NOT IN (N'int', N'bigint')
        THROW 50000, 'Expected dbo.Orders.OrderID to be int or bigint', 1;

    DECLARE @CreateTable nvarchar(max) = N'CREATE TABLE dbo.RefundRequests (
        RequestID bigint IDENTITY(1,1) NOT NULL PRIMARY KEY,
        OrderID ' + QUOTENAME(@OrderIDType) + N' NOT NULL,
        CustomerID bigint NOT NULL,
        RequestedCents bigint NOT NULL,
        Reason nvarchar(1000) NOT NULL,
        Status nvarchar(20) NOT NULL,
        CreatedAt datetimeoffset(7) NOT NULL,
        ClosedBy bigint NULL,
        ClosedAt datetimeoffset(7) NULL,
        CONSTRAINT FK_RefundRequests_Orders FOREIGN KEY (OrderID) REFERENCES dbo.Orders(OrderID),
        CONSTRAINT CK_RefundRequests_Amount CHECK (RequestedCents > 0),
        CONSTRAINT CK_RefundRequests_Status CHECK (
            (Status = ''pending'' AND ClosedBy IS NULL AND ClosedAt IS NULL) OR
            (Status = ''closed'' AND ClosedBy IS NOT NULL AND ClosedAt IS NOT NULL)
        )
    );';
    EXEC sys.sp_executesql @CreateTable;

    EXEC sys.sp_executesql N'
        CREATE UNIQUE INDEX UX_RefundRequests_PendingOrder
            ON dbo.RefundRequests(OrderID) WHERE Status = ''pending'';
        CREATE INDEX IX_RefundRequests_Status_RequestID
            ON dbo.RefundRequests(Status, RequestID DESC);';

    EXEC sys.sp_executesql N'CREATE TABLE dbo.RefundOperations (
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
        CONSTRAINT CK_RefundOperations_Environment CHECK (Environment IN (''sandbox'', ''production'')),
        CONSTRAINT CK_RefundOperations_Status CHECK (Status IN (''PREPARED'', ''PENDING'', ''COMPLETED'', ''FAILED'', ''REJECTED''))
    );';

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

    CREATE TABLE dbo.TrackingEvents (
        EventID varchar(255) NOT NULL PRIMARY KEY,
        Mode varchar(16) NOT NULL,
        ShipmentID varchar(255) NOT NULL,
        TrackerID varchar(255) NOT NULL,
        Status nvarchar(100) NOT NULL,
        TrackingCode nvarchar(255) NOT NULL,
        Carrier nvarchar(100) NOT NULL,
        PublicURL nvarchar(2048) NOT NULL,
        TrackerUpdatedAt datetimeoffset(7) NOT NULL,
        EventCreatedAt datetimeoffset(7) NOT NULL,
        ReceivedAt datetimeoffset(7) NOT NULL,
        CONSTRAINT CK_TrackingEvents_Mode CHECK (Mode IN ('test', 'production'))
    );

    CREATE INDEX IX_TrackingEvents_ShipmentTime
        ON dbo.TrackingEvents(ShipmentID, TrackerUpdatedAt DESC, EventCreatedAt DESC);

    SET @CreateTable = N'CREATE TABLE dbo.CheckoutPaymentAttempts (
        AttemptID bigint IDENTITY(1,1) NOT NULL PRIMARY KEY,
        OrderID ' + QUOTENAME(@OrderIDType) + N' NOT NULL,
        CustomerID bigint NOT NULL,
        IdempotencyKey varchar(45) NOT NULL,
        Environment varchar(16) NOT NULL,
        Status varchar(16) NOT NULL,
        PaymentID varchar(255) NULL,
        CreatedAt datetimeoffset(7) NOT NULL,
        UpdatedAt datetimeoffset(7) NOT NULL,
        CONSTRAINT FK_CheckoutPaymentAttempts_Order FOREIGN KEY (OrderID) REFERENCES dbo.Orders(OrderID),
        CONSTRAINT UQ_CheckoutPaymentAttempts_Order UNIQUE (OrderID),
        CONSTRAINT UQ_CheckoutPaymentAttempts_Key UNIQUE (IdempotencyKey),
        CONSTRAINT CK_CheckoutPaymentAttempts_Environment CHECK (Environment IN (''sandbox'', ''production'')),
        CONSTRAINT CK_CheckoutPaymentAttempts_Status CHECK (Status IN (''IN_FLIGHT'', ''COMPLETED'', ''FAILED''))
    );';
    EXEC sys.sp_executesql @CreateTable;

    EXEC sys.sp_executesql N'
        CREATE UNIQUE INDEX UX_CheckoutPaymentAttempts_ActiveCustomer
            ON dbo.CheckoutPaymentAttempts(CustomerID) WHERE Status = ''IN_FLIGHT'';';

    COMMIT TRANSACTION;
END TRY
BEGIN CATCH
    IF XACT_STATE() <> 0
        ROLLBACK TRANSACTION;
    THROW;
END CATCH;
