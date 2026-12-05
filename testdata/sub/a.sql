CREATE OR ALTER FUNCTION formen.fmt(@x float, @n int) RETURNS varchar(30)
AS
BEGIN
    RETURN LTRIM(STR(@x, 20, @n));
END;
GO


CREATE OR ALTER FUNCTION formen.fmt(@x float, @n int) RETURNS varchar(30)
AS
BEGIN
    RETURN LTRIM(STR(@x, 20, @n));
END;
GO

