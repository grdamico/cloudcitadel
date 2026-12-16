FROM python@sha256:1284ed9f6807edb3fb05db99bce501971395b964ea445bc6d19d4eb5712ffeb6
COPY opt/aws-emulator/ /opt/aws-emulator/
COPY --chmod=0444 probe.py /probe.py
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/python3", "-IB", "/probe.py"]
