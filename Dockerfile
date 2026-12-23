FROM scratch
COPY dist/robots-test /robots-test
USER 65532:65532
ENTRYPOINT ["/robots-test"]
CMD ["18"]
