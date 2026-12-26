-- Apply once to the intended SQL Server database after taking a backup.
SET XACT_ABORT ON;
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

CREATE UNIQUE INDEX UX_RefundRequests_PendingOrder
    ON dbo.RefundRequests(OrderID) WHERE Status = 'pending';

CREATE INDEX IX_RefundRequests_Status_RequestID
    ON dbo.RefundRequests(Status, RequestID DESC);

COMMIT TRANSACTION;
