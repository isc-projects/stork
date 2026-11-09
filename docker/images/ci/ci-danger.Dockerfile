# The official Danger image extended with the danger-commit_lint plugin used
# by the Stork Dangerfile.
FROM ghcr.io/danger/danger:v9.6.1
RUN echo 'gem "danger-commit_lint", "0.0.7"' >> "$BUNDLE_GEMFILE" \
    && bundle install \
    && git config --system --add safe.directory '*'
# Reset the "bundle exec danger" entrypoint so GitLab CI can run its script.
ENTRYPOINT []
