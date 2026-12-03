#!/bin/sh

TARGET="$1"

go tool ginkgo -v -focus="${TARGET}" .
RET=$?

exit $RET
