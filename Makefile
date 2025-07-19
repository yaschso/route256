include make/lint.mk
include make/build.mk
include make/run.mk
include make/monitoring.mk

lint: cart-lint loms-lint notifier-lint comments-lint

build: cart-build loms-build notifier-build comments-build