# Durable prepaid billing

Enable `billing.durable_prepaid: true` in standard mode on all gateway replicas after applying the migrations and draining legacy balance-billed requests. This mode uses native OpenAI Chat Completions API-key accounts and balance groups. With no private model aliases configured, the gateway accepts non-streaming Chat Completions and keeps the local usage and key billing endpoints available.

For each new request, send a nonzero UUID in `Idempotency-Key`. Reuse the same key and request body after transport errors or an uncertain response. Scope is per authenticated API key. The response includes `X-Billing-Request-ID`. A duplicate returns 409. The first inference attempt consumes the key, and the gateway discards its response body after sending it. A different body using the same key also returns 409.

The gateway requires a positive price estimate. `billing.inflight_reservation.max_reservation_usd`, if positive, rejects estimates above that amount. The estimate caps the customer's charge. When actual usage costs more than the hold, the wallet pays only the hold and the operator absorbs the difference. Both the quoted charge and the amount captured are available for reconciliation. Configure a separate provider budget.

## Private model aliases

Publish a product alias such as `chat-pro`. Describe its capabilities and public pricing so customers can integrate against the product name while the upstream mapping stays in the admin account configuration.

```yaml
billing:
  durable_prepaid: true
  private_model_aliases:
    - chat-pro
```

Apply migration 259 before enabling failover across replicas. Create an OpenAI-compatible balance group with native Chat Completions API-key accounts. Map `chat-pro` to the supported upstream model on each account. Set account priority to choose the primary and fallback providers. Keep group names, descriptions, translations and customer-visible group settings free of private model identifiers. Give customers the alias out of band. Private mode accepts `POST /v1/chat/completions` and `POST /chat/completions` with string `messages[].content` and one completion. Set `stream: true` for SSE and `stream_options.include_usage: true` to receive a final token-count frame. Customers can view wallet and usage totals in the panel.

The gateway rebuilds JSON and SSE from public fields. Completion IDs, SSE framing and response headers are gateway-generated. The user panel hides upstream-model fields, legacy model labels, detailed errors, model discovery and channel monitoring. Internal Billing retains the provider identifiers needed to reconcile charges.

- Before the first visible chunk, eligible upstream errors can switch providers within `gateway.max_account_switches`. Role-only frames and provider heartbeats stay buffered or suppressed. Configure `gateway.openai_first_output_timeout_seconds` to bound the time to first output per attempt and `gateway.stream_data_interval_timeout` to bound a stalled SSE connection.
- Once text reaches the client, the serving provider owns the stream. A later failure emits a generic SSE error and closes without `[DONE]`. Failures before the first write use generic JSON with HTTP 502 after an accepted hold.
- Failover moves the same durable hold and only reserves a positive difference if the next estimate is higher. The gateway charges terminal usage from the attempt that served the response at most once and sends `[DONE]` only after settlement. An interrupted attempt with confirmed final usage can still settle if it delivered text. Missing final usage leaves a hold for reconciliation. Providers may bill attempts superseded before customer output, so the operator bears those upstream costs.

Exact known upstream model identifiers are redacted from generated text on a best-effort basis. Generated text, output behavior, timing and per-token charges can still provide clues, and a model's identity claim does not verify which upstream answered. Serving a stable public price per alias can reduce pricing fingerprints. This switch does not change the billing price source.

### NanoGPT

Choose **NanoGPT** (`nanogpt`) when creating an API-key account. The default base URL is `https://api.nano-gpt.com/api/v1`, and the gateway calls `/api/v1/chat/completions` with the stored NanoGPT key as a Bearer token. An IPv6-only deployment can use `https://nano-gpt.com/api/v1`. Add the chosen host if your deployment supplies a custom upstream allowlist. [NanoGPT API hosts](https://docs.nano-gpt.com/api-reference/miscellaneous/api-hosts)

For a NanoGPT balance group, map each public alias in the account's `model_mapping`, for example `chat-pro` to `openai/gpt-4o-mini`. For cross-provider failover in private mode, put the native Chat Completions API-key accounts in a **Composite** balance group and map the same public alias on NanoGPT and OpenAI. The account pool can then switch providers before it sends any content. An explicit Composite route pins one provider. Apply the customer's token pricing on both provider scopes when using channel pricing for a shared alias. Use a provider model ID from the official model catalog. [NanoGPT quickstart](https://docs.nano-gpt.com/quickstart)

The adapter requests token usage from NanoGPT for both JSON and SSE. In private SSE the public payload omits NanoGPT-specific pricing, reasoning and provider-selection metadata. The customer cannot override NanoGPT's provider or billing mode through inbound headers. If an interrupted stream needs reconciliation, look up the NanoGPT request ID in the internal gateway logs or the settlement record and use NanoGPT's request-billing endpoint with the same upstream key. A missing vendor record can reflect delayed accounting. [NanoGPT request billing](https://docs.nano-gpt.com/api-reference/endpoint/request-billing)

#### NanoGPT image and video generation

Apply migration 260. Use a Standard-mode NanoGPT balance group or a Composite balance group with an explicit route to NanoGPT for each media model. Enable **Allow image and video generation** in the NanoGPT group or **Allow image generation** in the Composite group. This setting controls both creation endpoints. Map the public model aliases to NanoGPT model IDs and add those aliases to `billing.private_model_aliases` when using private mode. Configure an explicit positive selling price on the group or channel. Image pricing uses `image` or `per_request`, per image. Use `video` for a price per requested second or `per_request` for a flat price per video.

| Gateway endpoint | Request and result |
| --- | --- |
| `POST /v1/images/generations` | Send `model`, `prompt` and optionally `n` (1–4), `size` and `quality`. Returns `data[].b64_json`. The gateway charges for the images returned. |
| `POST /v1/videos` or `POST /v1/videos/generations` | Send `model`, `prompt` and the selected model's duration format, such as `"duration":"5s"`, `"duration":5` or `"seconds":"4"`. Optional fields are `resolution` and `aspect_ratio`. Returns an opaque gateway job ID. |
| `GET /v1/videos/{id}` | Poll using the original API key. A completed job returns the public alias and a gateway-relative `content_url`. |
| `GET /v1/videos/{id}/content` | Download using the original API key. The gateway serves supported video types and single byte-range responses from NanoGPT's hosted content endpoint. |

Both creation endpoints require JSON and a UUID in `Idempotency-Key`. Each reserves the quoted cost before submission. Repeating a saved video submission with its original key and body returns the existing job ID. Polling a completed video settles the hold once. A provider-confirmed failed or canceled video returns the hold. Video status and download remain accessible at zero available balance.

This adapter supports text-to-image and text-to-video with NanoGPT-hosted output. Choose video models that use NanoGPT's hosted content endpoint. NanoGPT can expire stored files after about one day. A transport failure, unrecognized result, unsupported video URL, or a crash before the provider job ID is stored can leave a hold for reconciliation. Media submission is never retried on another account after it reaches the upstream. The gateway projects the API fields and headers, while the generated media bytes can carry model-specific content or embedded metadata. [Image API](https://docs.nano-gpt.com/api-reference/endpoint/image-generation-openai) · [Video API](https://docs.nano-gpt.com/api-reference/endpoint/video-generation) · [Status API](https://docs.nano-gpt.com/api-reference/endpoint/video-status-unified)

### Request tracing

Each accepted hold gets a gateway-generated UUID. The gateway returns it as `X-Gateway-Trace-ID` and sends it to the native Chat Completions upstream as `X-Client-Request-ID`. Gateway logs, the hold and the financial receipt carry this ID. The receipt also records the provider's `X-Request-ID` when available. Use the gateway ID to find the hold even if the provider response or final receipt is absent.

```sql
SELECT p.request_id, p.state, p.held_amount, p.superseded_attempts, s.balance_cost, s.upstream_request_id
FROM prepaid_usage_requests p
LEFT JOIN usage_billing_settlements s USING (api_key_id, request_id)
WHERE p.gateway_trace_id = $1::uuid;
```

For older rows without a trace ID, use the API key ID and `X-Billing-Request-ID`. The trace ID is stable across failover. `superseded_attempts` records prior accounts, models and upstream request IDs when available. The receipt identifies the settled attempt.

| State | Meaning | How to handle it |
|---|---|---|
| `held` | PostgreSQL moved the estimated amount from available to frozen before upstream I/O. The result may be unknown after a crash or transport failure. | Verify with the provider before clearing. Reusing the idempotency key never calls the provider again. There is no blind expiry or automatic charge. |
| `ready` | The exact billing command has been saved after the provider returned usage. | Retry the same request with the same API key, body and idempotency key. The gateway finishes settlement from the saved command and returns 409. |
| `settled` | The wallet capture, refund of the unused hold, database quota updates for the API key and provider account, dedup key and financial receipt committed together. | A retry returns 409. Use the durable receipt for reconciliation. |
| `released` | An operator returned the hold after confirming that no usage should be charged. | The idempotency key remains consumed. |

The table `prepaid_usage_requests` keeps timestamps, provider account ID, model, held amount, a fingerprint of the incoming body and, once ready, the quoted settlement command. Query the oldest `held` and `ready` records when reconciling. A crash after a hold can leave the upstream outcome unknown. Stop or drain affected workers and confirm that outcome with the provider before making manual adjustments. Invalidate the user balance cache following any manual release.

For a confirmed zero-charge request, an operator can release **one** `held` request with the statement below. Bind `$1` to the numeric API key ID and `$2` to the exact billing request ID. Record the provider evidence in the incident ticket. Check that the statement returned the target row before considering the hold released.

```sql
WITH candidate AS (
    SELECT api_key_id, request_id, user_id, held_amount
    FROM prepaid_usage_requests
    WHERE api_key_id = $1 AND request_id = $2 AND state = 'held'
    FOR UPDATE
), restored AS (
    UPDATE users u
    SET balance = u.balance + c.held_amount,
        frozen_balance = u.frozen_balance - c.held_amount,
        updated_at = now()
    FROM candidate c
    WHERE u.id = c.user_id AND u.frozen_balance >= c.held_amount
    RETURNING u.id
)
UPDATE prepaid_usage_requests p SET state = 'released', updated_at = now()
FROM candidate c, restored r
WHERE r.id = c.user_id AND p.api_key_id = c.api_key_id AND p.request_id = c.request_id
RETURNING p.api_key_id, p.request_id, p.held_amount;
```

Before disabling the mode, drain prepaid inference, reconcile pending holds and process staged settlements. Usage analytics and per-user platform quota projections can lag after recovery from a staged command. Reconcile wallet charges against the financial receipt.
