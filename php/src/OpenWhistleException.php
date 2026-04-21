<?php

declare(strict_types=1);

namespace OpenWhistle;

use Exception;
use Throwable;

final class OpenWhistleException extends Exception
{
    public function __construct(
        string $message,
        public readonly int $statusCode,
        public readonly mixed $detail = null,
        ?Throwable $previous = null,
    ) {
        parent::__construct($message, $statusCode, $previous);
    }
}
