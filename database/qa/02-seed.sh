#!/bin/sh
set -eu

: "${QA_SEED_PASSWORD:?QA_SEED_PASSWORD must be set}"

psql \
  --set=ON_ERROR_STOP=1 \
  --set="qa_seed_password=${QA_SEED_PASSWORD}" \
  --username="${POSTGRES_USER}" \
  --dbname="${POSTGRES_DB}" \
  --file=/qa/qa_seed.sql
