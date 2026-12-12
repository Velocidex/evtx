# A Golang EVTX Parser

This parser is based on code by https://github.com/KasperskyLab/ForensicsTools

To write one JSON object per line, run `dumpevtx parse --format=jsonl --output=events.jsonl Security.evtx`.
Omit `--output` to stream the same records to standard output.
