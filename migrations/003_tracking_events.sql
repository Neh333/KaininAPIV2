-- Apply after backup and validation in a test database.
SET XACT_ABORT ON;
BEGIN TRANSACTION;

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

COMMIT TRANSACTION;
