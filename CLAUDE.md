ukrailtui
---------

- a TUI in golang to view UK National Rail journey times
- uses API key (either from env VAR NATRAIL_API or config file) from https://raildata.org.uk/dashboard/dataProduct/P-d81d6eaf-8060-4467-a339-1c833e50cbbe/discussion
- similar setup to https://github.com/jfparis/homeassistant_nationalrail
- should take source & destination station codes (eg UPM & LHS)
- should allow refresh with 'r', but not more often than every 15 seconds
- should auto refresh every minute
- should default to last journey searched (persists in config file)
