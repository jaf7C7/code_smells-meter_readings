# Ticket: smart-meter readings

The supplier is moving us to smart-meter exports next month. Readings
will arrive semicolon-separated, with a full timestamp and kWh to one
decimal place:

    E10K04417;2025-11-01T00:30:00Z;10250.4

Statements should look exactly as they do now, with the units used
rounded to the nearest whole kWh.
