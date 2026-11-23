<?php
/**
 * Builder-only benchmark for the upstream Appwrite\Query implementation.
 *
 * Loads the request corpus once, then rebuilds every query $repeat times,
 * measuring only the loop with hrtime(). Startup cost is reported separately
 * by the caller so the comparison stays honest.
 */
declare(strict_types=1);

require __DIR__ . '/upstream/Query.php';

$path = $argv[1] ?? null;
$repeat = (int) ($argv[2] ?? 100);
if ($path === null || $repeat < 1) {
    fwrite(STDERR, "usage: bench.php <requests.jsonl|corpus-dir> <repeat>\n");
    exit(2);
}

if (is_dir($path)) {
    $files = glob(rtrim($path, '/') . '/*.json');
    sort($files, SORT_STRING);
    if ($files === false || $files === []) {
        fwrite(STDERR, "no corpus files in {$path}\n");
        exit(2);
    }
} else {
    $files = [$path];
}

$requests = [];
foreach ($files as $file) {
    $input = fopen($file, 'rb');
    if ($input === false) {
        fwrite(STDERR, "cannot open {$file}\n");
        exit(2);
    }
    while (($line = fgets($input)) !== false) {
        $line = trim($line);
        if ($line === '') {
            continue;
        }
        $requests[] = json_decode($line, true, 512, JSON_THROW_ON_ERROR);
    }
    fclose($input);
}
if ($requests === []) {
    fwrite(STDERR, "empty corpus: {$path}\n");
    exit(2);
}

$checksum = 0;
$start = hrtime(true);
for ($round = 0; $round < $repeat; $round++) {
    foreach ($requests as $request) {
        $result = \Appwrite\Query::{$request['m']}(...($request['args'] ?? []));
        if (is_array($result)) {
            $checksum += count($result);
        } else {
            $checksum += strlen($result);
        }
    }
}
$elapsed = hrtime(true) - $start;

echo json_encode([
    'impl' => 'php-appwrite-query',
    'requests' => count($requests),
    'repeat' => $repeat,
    'loop_ns' => $elapsed,
    'checksum' => $checksum,
], JSON_UNESCAPED_SLASHES), "\n";
