# Tasks

The test list, from the scenarios of the spec `model-proxy`, in the order they will be taken.

## 1. What the proxy has to be given

- [ ] 1.1 Scenario "No address of the model"
- [ ] 1.2 Scenario "No certificates to trust"
- [ ] 1.3 Scenario "Several are missing"
- [ ] 1.4 Scenario "The proxy can't start", also when `ANTHROPIC_CA` names a file that isn't there

## 2. Whom it trusts

- [ ] 2.1 Scenario "A server that isn't Anthropic's": a certificate for another name, signed by the authority the proxy was given
- [ ] 2.2 The same scenario: a certificate for `api.anthropic.com` that no public authority signed, when the proxy is given the public ones as in production, in `/etc/ssl/certs/ca-certificates.crt`

## 3. Documentation

- [ ] 3.1 `docs/sandbox.md`, "The model proxy", says that the proxy is given the address and the certificates to trust, by which settings, and that it doesn't start without them
