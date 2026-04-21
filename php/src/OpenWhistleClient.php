<?php

declare(strict_types=1);

namespace OpenWhistle;

use GuzzleHttp\Client;
use GuzzleHttp\Exception\RequestException;

/**
 * Minimal OpenWhistle REST client (Bearer API key).
 */
final class OpenWhistleClient
{
    private readonly Client $http;

    /**
     * @param non-empty-string $baseUrl API root, no trailing slash
     * @param non-empty-string $apiKey owk_live_…
     * @param non-empty-string|null $workspaceId Optional X-Workspace-Id
     */
    public function __construct(
        private readonly string $baseUrl,
        private readonly string $apiKey,
        private readonly ?string $workspaceId = null,
        ?Client $http = null,
    ) {
        $this->http = $http ?? new Client([
            'base_uri' => rtrim($baseUrl, '/') . '/',
            'timeout' => 120,
        ]);
    }

    /**
     * @return array<string, string>
     */
    private function headers(bool $json = false): array
    {
        $h = [
            'Accept' => 'application/json',
            'Authorization' => 'Bearer ' . $this->apiKey,
        ];
        if ($this->workspaceId !== null && $this->workspaceId !== '') {
            $h['X-Workspace-Id'] = $this->workspaceId;
        }
        if ($json) {
            $h['Content-Type'] = 'application/json';
        }
        return $h;
    }

    /**
     * @throws OpenWhistleException
     */
    private function decodeResponse(\Psr\Http\Message\ResponseInterface $response): mixed
    {
        $body = (string) $response->getBody();
        if ($body === '') {
            return null;
        }
        $data = json_decode($body, true);
        if (json_last_error() === JSON_ERROR_NONE) {
            return $data;
        }
        return $body;
    }

    /**
     * @throws OpenWhistleException
     */
    private function throwIfError(\Psr\Http\Message\ResponseInterface $response, mixed $parsed): void
    {
        if ($response->getStatusCode() < 400) {
            return;
        }
        $detail = $parsed;
        $message = is_string($parsed) ? $parsed : (string) $response->getReasonPhrase();
        if (is_array($parsed) && isset($parsed['detail']) && is_string($parsed['detail'])) {
            $message = $parsed['detail'];
        }
        throw new OpenWhistleException($message, $response->getStatusCode(), $detail);
    }

    public function listAgents(): mixed
    {
        $r = $this->http->get('v1/agents', ['headers' => $this->headers()]);
        $p = $this->decodeResponse($r);
        $this->throwIfError($r, $p);
        return $p;
    }

    public function getAgent(string $agentId): mixed
    {
        $r = $this->http->get('v1/agents/' . rawurlencode($agentId), ['headers' => $this->headers()]);
        $p = $this->decodeResponse($r);
        $this->throwIfError($r, $p);
        return $p;
    }

    /**
     * @param array<string, mixed> $body
     */
    public function createAgent(array $body): mixed
    {
        $r = $this->http->post('v1/agents', [
            'headers' => $this->headers(true),
            'body' => json_encode($body, JSON_THROW_ON_ERROR),
        ]);
        $p = $this->decodeResponse($r);
        $this->throwIfError($r, $p);
        return $p;
    }

    /**
     * @param array<string, mixed> $patch
     */
    public function updateAgent(string $agentId, array $patch): mixed
    {
        $r = $this->http->patch('v1/agents/' . rawurlencode($agentId), [
            'headers' => $this->headers(true),
            'body' => json_encode($patch, JSON_THROW_ON_ERROR),
        ]);
        $p = $this->decodeResponse($r);
        $this->throwIfError($r, $p);
        return $p;
    }

    public function deleteAgent(string $agentId): void
    {
        $r = $this->http->delete('v1/agents/' . rawurlencode($agentId), ['headers' => $this->headers()]);
        $p = $this->decodeResponse($r);
        $this->throwIfError($r, $p);
    }

    /**
     * @param array<string, mixed>|null $options JSON run options
     * @param resource|string $file File path or stream resource
     *
     * @throws OpenWhistleException
     */
    public function createRun(string $agentId, mixed $file, ?string $filename = null, ?array $options = null): mixed
    {
        $multipart = [
            [
                'name' => 'file',
                'contents' => is_string($file) ? fopen($file, 'rb') : $file,
                'filename' => $filename ?? 'audio.wav',
            ],
        ];
        if ($options !== null) {
            $multipart[] = [
                'name' => 'options',
                'contents' => json_encode($options, JSON_THROW_ON_ERROR),
            ];
        }
        try {
            $r = $this->http->post('v1/agents/' . rawurlencode($agentId) . '/runs', [
                'headers' => $this->headers(),
                'multipart' => $multipart,
            ]);
        } catch (RequestException $e) {
            $resp = $e->getResponse();
            if ($resp !== null) {
                $p = $this->decodeResponse($resp);
                $this->throwIfError($resp, $p);
            }
            throw new OpenWhistleException($e->getMessage(), 0, null, $e);
        }
        $p = $this->decodeResponse($r);
        $this->throwIfError($r, $p);
        return $p;
    }

    public function listRuns(int $limit = 50): mixed
    {
        $r = $this->http->get('v1/runs', [
            'headers' => $this->headers(),
            'query' => ['limit' => $limit],
        ]);
        $p = $this->decodeResponse($r);
        $this->throwIfError($r, $p);
        return $p;
    }

    public function listAgentRuns(string $agentId, int $limit = 50): mixed
    {
        $r = $this->http->get('v1/agents/' . rawurlencode($agentId) . '/runs', [
            'headers' => $this->headers(),
            'query' => ['limit' => $limit],
        ]);
        $p = $this->decodeResponse($r);
        $this->throwIfError($r, $p);
        return $p;
    }

    public function getRun(string $runId): mixed
    {
        $r = $this->http->get('v1/runs/' . rawurlencode($runId), ['headers' => $this->headers()]);
        $p = $this->decodeResponse($r);
        $this->throwIfError($r, $p);
        return $p;
    }

    public function getReportJson(string $runId): mixed
    {
        $r = $this->http->get('v1/runs/' . rawurlencode($runId) . '/report.json', ['headers' => $this->headers()]);
        $p = $this->decodeResponse($r);
        $this->throwIfError($r, $p);
        return $p;
    }

    public function getReportMarkdown(string $runId): string
    {
        $r = $this->http->get('v1/runs/' . rawurlencode($runId) . '/report.md', [
            'headers' => $this->headers() + ['Accept' => 'text/markdown, text/plain, */*'],
        ]);
        $body = (string) $r->getBody();
        if ($r->getStatusCode() >= 400) {
            $p = json_decode($body, true);
            $this->throwIfError($r, is_array($p) ? $p : $body);
        }
        return $body;
    }
}
