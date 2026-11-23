<?php
/**
 * Corpus oracle for unofficial-appwrite-query-go.
 *
 * Reads one JSON request per line, calls the upstream Appwrite\Query API, and
 * writes one canonical JSON result per line. The expected files under
 * testdata/expected were produced with this script before the Go port existed.
 *
 * Request:  {"m":"equal","args":["attr","s"]}
 * Response: {"method":"equal","attribute":"attr","values":["s"]}
 */
declare(strict_types=1);

require __DIR__ . '/upstream/Query.php';

$path = $argv[1] ?? 'php://stdin';
$input = fopen($path, 'rb');
if ($input === false) {
    fwrite(STDERR, "cannot open {$path}\n");
    exit(2);
}

while (($line = fgets($input)) !== false) {
    $line = trim($line);
    if ($line === '') {
        continue;
    }
    $request = json_decode($line, true, 512, JSON_THROW_ON_ERROR);
    $args = $request['args'] ?? [];
    $result = \Appwrite\Query::{$request['m']}(...$args);
    if (is_array($result)) {
        $result = array_map(
            static fn (string $item): mixed => json_decode($item, true, 512, JSON_THROW_ON_ERROR),
            $result,
        );
    } else {
        $result = json_decode($result, true, 512, JSON_THROW_ON_ERROR);
    }
    echo json_encode($result, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE), "\n";
}
