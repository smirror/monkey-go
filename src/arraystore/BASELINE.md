# Initial array storage experiment (2026-12-08 JST)

Measured on the PR #338 merge candidate `09fc10bd2a2c90e5bcc5eb7e324f95571dd9e08d` (head `0a02723`).
[CI workflow](https://github.com/smirror/monkey-go/actions/runs/47853552220),
[raw artifact](https://github.com/smirror/monkey-go/actions/runs/47853552220/artifacts/16074264912).

- AMD EPYC 9V74 80-Core Processor, linux/amd64, Go 1.27.4.
- GOMAXPROCS=1, GOGC=100, GOMEMLIMIT=off, three 50 ms samples per condition.
- 150 benchmark conditions, three complete samples each. Go/lint/performance CI succeeded.
- These are same-job storage microbenchmarks, not a measured end-to-end interpreter speedup. Boxed inputs are preallocated. Allocated bytes are cumulative allocation per operation, not retained heap.

## Decision

| Case | Flat | Chunked |
| --- | ---: | ---: |
| i64, 16, repeated append | 410 ns / 1,136 B | 1,023 ns / 1,520 B |
| i64, 256, repeated append | 30.98 µs / 278,256 B | 26.83 µs / 84,416 B |
| i64, 4096, repeated append | 5.67 ms / 70,692,600 B | 1.17 ms / 4,480,518 B |
| i64, 4096, snapshot update | 2.31 µs / 32,768 B | 0.45 µs / 2,304 B |
| u8, 4096, repeated append | 0.887 ms / 8,943,472 B | 1.022 ms / 3,537,425 B |

- Keep a contiguous representation for small arrays. Chunked storage is promising for append/update-heavy large arrays, particularly boxed/i64/f64. For u8 the reduced allocation does not imply a latency improvement.
- Packing 4096 prebuilt values into flat storage requires 65,536 B/op for boxed interface slots, 32,768 B/op for i64/f64, 16,384 B/op for f32 and 4,096 B/op for u8. This excludes the existing boxed objects themselves.
- Materializing a boxed host slice costs 98,304 B/op and 4,097 allocs/op for packed i64/f64 at 4096 elements, compared with 65,536 B/op and one allocation for the preboxed representation. Raw scan results therefore cannot predict interpreter performance if every element is boxed at read time.
- Next integration gate: representation-independent array accessors and an end-to-end experiment retaining the host contract; measure push, update, scan and generic/mixed fallback with the same #336 workloads. Evaluate typed fast paths before making packing unconditional. A fixed threshold or a tree implementation is not yet justified.

## All measurements

Time median and observed range, allocation medians, one complete operation per row.

| Workload | ns/op median | ns/op range | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| n16/boxed/flat/construct | 110.1 | 108.9–111.9 | 256 | 1 |
| n16/boxed/flat/append_all | 1,146 | 1,117–1,160 | 2,176 | 16 |
| n16/boxed/flat/scan | 84.57 | 83.74–87 | 0 | 0 |
| n16/boxed/flat/update_snapshot | 118.1 | 115.7–123.5 | 256 | 1 |
| n16/boxed/flat/host_boxed_copy | 140.2 | 138.3–141.6 | 256 | 1 |
| n16/boxed/chunked/construct | 136.6 | 136–138.6 | 280 | 2 |
| n16/boxed/chunked/append_all | 1,737 | 1,692–1,743 | 2,560 | 32 |
| n16/boxed/chunked/scan | 83.33 | 82.61–84.19 | 0 | 0 |
| n16/boxed/chunked/update_snapshot | 151.2 | 150.3–156.9 | 280 | 2 |
| n16/boxed/chunked/host_boxed_copy | 143.8 | 142.6–146.5 | 256 | 1 |
| n16/i64/flat/construct | 31.67 | 31.64–32.74 | 128 | 1 |
| n16/i64/flat/append_all | 410.2 | 404.2–415.9 | 1,136 | 16 |
| n16/i64/flat/scan | 79.85 | 79.73–80.66 | 0 | 0 |
| n16/i64/flat/update_snapshot | 33.6 | 33.37–35.59 | 128 | 1 |
| n16/i64/flat/host_boxed_copy | 262.1 | 255.5–263.2 | 384 | 17 |
| n16/i64/chunked/construct | 59.28 | 58.93–60.76 | 152 | 2 |
| n16/i64/chunked/append_all | 1,023 | 998.6–1,043 | 1,520 | 32 |
| n16/i64/chunked/scan | 92.19 | 88.54–92.77 | 0 | 0 |
| n16/i64/chunked/update_snapshot | 75.37 | 69.11–95.5 | 152 | 2 |
| n16/i64/chunked/host_boxed_copy | 268.5 | 265.6–272.6 | 384 | 17 |
| n16/u8/flat/construct | 22.14 | 21.71–23.77 | 16 | 1 |
| n16/u8/flat/append_all | 259.1 | 257.1–262.7 | 160 | 16 |
| n16/u8/flat/scan | 84.35 | 83.12–84.58 | 0 | 0 |
| n16/u8/flat/update_snapshot | 23.07 | 22.78–23.09 | 16 | 1 |
| n16/u8/flat/host_boxed_copy | 537.9 | 535.8–542 | 768 | 17 |
| n16/u8/chunked/construct | 46.56 | 45.81–46.92 | 40 | 2 |
| n16/u8/chunked/append_all | 794.6 | 778.1–803.9 | 544 | 32 |
| n16/u8/chunked/scan | 81.89 | 81.09–82.76 | 0 | 0 |
| n16/u8/chunked/update_snapshot | 58.33 | 57.88–59.97 | 40 | 2 |
| n16/u8/chunked/host_boxed_copy | 516.4 | 513.5–522.3 | 768 | 17 |
| n16/f32/flat/construct | 25.82 | 25.51–26.21 | 64 | 1 |
| n16/f32/flat/append_all | 348.1 | 345.3–361.2 | 608 | 16 |
| n16/f32/flat/scan | 80.19 | 80–82.62 | 0 | 0 |
| n16/f32/flat/update_snapshot | 26.96 | 26.2–27.63 | 64 | 1 |
| n16/f32/flat/host_boxed_copy | 232.4 | 231.6–237.8 | 320 | 17 |
| n16/f32/chunked/construct | 51.49 | 51.27–51.62 | 88 | 2 |
| n16/f32/chunked/append_all | 914 | 910.5–923.5 | 992 | 32 |
| n16/f32/chunked/scan | 82.8 | 81.86–84.77 | 0 | 0 |
| n16/f32/chunked/update_snapshot | 61.89 | 61.42–65.51 | 88 | 2 |
| n16/f32/chunked/host_boxed_copy | 233.8 | 230.1–235 | 320 | 17 |
| n16/f64/flat/construct | 31.66 | 30.39–31.87 | 128 | 1 |
| n16/f64/flat/append_all | 394.6 | 390.7–411.7 | 1,136 | 16 |
| n16/f64/flat/scan | 81.99 | 81.58–82.11 | 0 | 0 |
| n16/f64/flat/update_snapshot | 32.12 | 31.68–33.24 | 128 | 1 |
| n16/f64/flat/host_boxed_copy | 253.8 | 251.3–260.8 | 384 | 17 |
| n16/f64/chunked/construct | 55.22 | 54.44–57.2 | 152 | 2 |
| n16/f64/chunked/append_all | 945.2 | 932–955.7 | 1,520 | 32 |
| n16/f64/chunked/scan | 85.16 | 83.81–86.52 | 0 | 0 |
| n16/f64/chunked/update_snapshot | 65.61 | 65.4–88.88 | 152 | 2 |
| n16/f64/chunked/host_boxed_copy | 258.5 | 253.2–262.4 | 384 | 17 |
| n256/boxed/flat/construct | 1,103 | 1,054–1,156 | 4,864 | 1 |
| n256/boxed/flat/append_all | 156,411 | 153,515–156,887 | 563,264 | 256 |
| n256/boxed/flat/scan | 1,242 | 1,215–1,250 | 0 | 0 |
| n256/boxed/flat/update_snapshot | 1,079 | 1,055–1,100 | 4,864 | 1 |
| n256/boxed/flat/host_boxed_copy | 1,778 | 1,732–1,784 | 4,864 | 1 |
| n256/boxed/chunked/construct | 1,456 | 1,403–1,791 | 4,776 | 7 |
| n256/boxed/chunked/append_all | 66,641 | 64,940–68,390 | 156,928 | 512 |
| n256/boxed/chunked/scan | 1,271 | 1,263–1,273 | 0 | 0 |
| n256/boxed/chunked/update_snapshot | 386.8 | 382.5–389.1 | 1,248 | 2 |
| n256/boxed/chunked/host_boxed_copy | 1,851 | 1,810–1,855 | 4,864 | 1 |
| n256/i64/flat/construct | 178.8 | 176.5–179.8 | 2,048 | 1 |
| n256/i64/flat/append_all | 30,984 | 30,680–31,171 | 278,256 | 256 |
| n256/i64/flat/scan | 1,192 | 1,189–1,202 | 0 | 0 |
| n256/i64/flat/update_snapshot | 180.9 | 177.2–184.3 | 2,048 | 1 |
| n256/i64/flat/host_boxed_copy | 3,770 | 3,751–3,865 | 6,912 | 257 |
| n256/i64/chunked/construct | 380.6 | 379.5–395.8 | 2,216 | 7 |
| n256/i64/chunked/append_all | 26,829 | 26,610–27,751 | 84,416 | 512 |
| n256/i64/chunked/scan | 1,365 | 1,351–1,365 | 0 | 0 |
| n256/i64/chunked/update_snapshot | 130.5 | 129.3–136.8 | 608 | 2 |
| n256/i64/chunked/host_boxed_copy | 3,818 | 3,803–3,887 | 6,912 | 257 |
| n256/u8/flat/construct | 43.25 | 42.52–43.53 | 256 | 1 |
| n256/u8/flat/append_all | 8,981 | 8,974–9,060 | 34,656 | 256 |
| n256/u8/flat/scan | 1,283 | 1,282–1,305 | 0 | 0 |
| n256/u8/flat/update_snapshot | 44.45 | 44.18–45.99 | 256 | 1 |
| n256/u8/flat/host_boxed_copy | 8,134 | 8,102–8,404 | 13,056 | 257 |
| n256/u8/chunked/construct | 214.1 | 210.3–214.4 | 424 | 7 |
| n256/u8/chunked/append_all | 18,806 | 18,692–19,001 | 25,472 | 512 |
| n256/u8/chunked/scan | 1,265 | 1,264–1,279 | 0 | 0 |
| n256/u8/chunked/update_snapshot | 88.16 | 85.9–90.6 | 160 | 2 |
| n256/u8/chunked/host_boxed_copy | 8,474 | 8,387–8,504 | 13,056 | 257 |
| n256/f32/flat/construct | 103.5 | 101.3–104.3 | 1,024 | 1 |
| n256/f32/flat/append_all | 19,787 | 19,303–19,827 | 138,720 | 256 |
| n256/f32/flat/scan | 1,290 | 1,289–1,307 | 0 | 0 |
| n256/f32/flat/update_snapshot | 102.2 | 100.6–107.7 | 1,024 | 1 |
| n256/f32/flat/host_boxed_copy | 3,588 | 3,516–3,632 | 5,888 | 257 |
| n256/f32/chunked/construct | 305.3 | 299.9–306.1 | 1,192 | 7 |
| n256/f32/chunked/append_all | 23,117 | 22,617–23,246 | 50,560 | 512 |
| n256/f32/chunked/scan | 1,306 | 1,306–1,313 | 0 | 0 |
| n256/f32/chunked/update_snapshot | 112 | 111.9–118.4 | 352 | 2 |
| n256/f32/chunked/host_boxed_copy | 3,598 | 3,485–3,629 | 5,888 | 257 |
| n256/f64/flat/construct | 179.9 | 177.2–183.8 | 2,048 | 1 |
| n256/f64/flat/append_all | 32,433 | 32,079–32,962 | 278,256 | 256 |
| n256/f64/flat/scan | 1,312 | 1,300–1,318 | 0 | 0 |
| n256/f64/flat/update_snapshot | 185.3 | 184.9–190.7 | 2,048 | 1 |
| n256/f64/flat/host_boxed_copy | 3,857 | 3,835–3,923 | 6,912 | 257 |
| n256/f64/chunked/construct | 391.4 | 389.9–403.2 | 2,216 | 7 |
| n256/f64/chunked/append_all | 27,212 | 26,633–27,593 | 84,416 | 512 |
| n256/f64/chunked/scan | 1,339 | 1,326–1,341 | 0 | 0 |
| n256/f64/chunked/update_snapshot | 132.9 | 130.7–136.3 | 608 | 2 |
| n256/f64/chunked/host_boxed_copy | 3,957 | 3,908–3,959 | 6,912 | 257 |
| n4096/boxed/flat/construct | 19,328 | 19,032–19,409 | 65,536 | 1 |
| n4096/boxed/flat/append_all | 44,332,570 | 41,775,196–50,945,146 | 144,430,400 | 4,096 |
| n4096/boxed/flat/scan | 20,535 | 20,253–20,738 | 0 | 0 |
| n4096/boxed/flat/update_snapshot | 25,275 | 19,676–25,769 | 65,536 | 1 |
| n4096/boxed/flat/host_boxed_copy | 30,192 | 29,776–30,869 | 65,536 | 1 |
| n4096/boxed/chunked/construct | 25,126 | 24,658–25,530 | 77,160 | 71 |
| n4096/boxed/chunked/append_all | 2,100,136 | 2,073,678–2,139,019 | 5,640,704 | 8,192 |
| n4096/boxed/chunked/scan | 20,921 | 20,913–21,048 | 0 | 0 |
| n4096/boxed/chunked/update_snapshot | 800.5 | 789.1–971 | 2,944 | 2 |
| n4096/boxed/chunked/host_boxed_copy | 29,956 | 29,103–29,984 | 65,536 | 1 |
| n4096/i64/flat/construct | 2,311 | 2,309–2,314 | 32,768 | 1 |
| n4096/i64/flat/append_all | 5,672,379 | 5,670,684–5,735,074 | 70,692,600 | 4,096 |
| n4096/i64/flat/scan | 18,993 | 18,901–19,089 | 0 | 0 |
| n4096/i64/flat/update_snapshot | 2,308 | 2,262–2,346 | 32,768 | 1 |
| n4096/i64/flat/host_boxed_copy | 55,606 | 55,493–56,535 | 98,304 | 4,097 |
| n4096/i64/chunked/construct | 5,287 | 5,183–5,392 | 36,200 | 71 |
| n4096/i64/chunked/append_all | 1,170,709 | 1,169,106–1,184,320 | 4,480,518 | 8,192 |
| n4096/i64/chunked/scan | 21,309 | 21,109–21,362 | 0 | 0 |
| n4096/i64/chunked/update_snapshot | 450.8 | 448.6–452.8 | 2,304 | 2 |
| n4096/i64/chunked/host_boxed_copy | 60,642 | 59,816–60,735 | 98,304 | 4,097 |
| n4096/u8/flat/construct | 350 | 341.6–358.5 | 4,096 | 1 |
| n4096/u8/flat/append_all | 886,638 | 874,660–892,256 | 8,943,472 | 4,096 |
| n4096/u8/flat/scan | 20,400 | 20,388–20,700 | 0 | 0 |
| n4096/u8/flat/update_snapshot | 339.2 | 338–348 | 4,096 | 1 |
| n4096/u8/flat/host_boxed_copy | 126,458 | 123,596–126,468 | 196,608 | 4,097 |
| n4096/u8/chunked/construct | 2,577 | 2,519–2,602 | 7,528 | 71 |
| n4096/u8/chunked/append_all | 1,022,053 | 1,011,870–1,031,273 | 3,537,425 | 8,192 |
| n4096/u8/chunked/scan | 20,317 | 20,282–20,464 | 0 | 0 |
| n4096/u8/chunked/update_snapshot | 389.9 | 380–415 | 1,856 | 2 |
| n4096/u8/chunked/host_boxed_copy | 128,284 | 125,215–128,499 | 196,608 | 4,097 |
| n4096/f32/flat/construct | 1,296 | 1,293–1,326 | 16,384 | 1 |
| n4096/f32/flat/append_all | 2,913,694 | 2,894,315–2,944,165 | 35,454,432 | 4,096 |
| n4096/f32/flat/scan | 20,510 | 20,488–20,599 | 0 | 0 |
| n4096/f32/flat/update_snapshot | 1,305 | 1,293–1,358 | 16,384 | 1 |
| n4096/f32/flat/host_boxed_copy | 54,411 | 52,980–55,890 | 81,920 | 4,097 |
| n4096/f32/chunked/construct | 3,873 | 3,791–3,898 | 19,816 | 71 |
| n4096/f32/chunked/append_all | 1,070,224 | 1,066,808–1,084,590 | 3,938,816 | 8,192 |
| n4096/f32/chunked/scan | 20,323 | 20,171–20,649 | 0 | 0 |
| n4096/f32/chunked/update_snapshot | 407.4 | 397.9–428.6 | 2,048 | 2 |
| n4096/f32/chunked/host_boxed_copy | 54,250 | 53,827–54,587 | 81,920 | 4,097 |
| n4096/f64/flat/construct | 2,379 | 2,315–2,501 | 32,768 | 1 |
| n4096/f64/flat/append_all | 5,821,067 | 5,659,868–5,924,845 | 70,692,600 | 4,096 |
| n4096/f64/flat/scan | 20,597 | 20,372–20,620 | 0 | 0 |
| n4096/f64/flat/update_snapshot | 2,399 | 2,355–2,436 | 32,768 | 1 |
| n4096/f64/flat/host_boxed_copy | 58,536 | 58,495–60,408 | 98,304 | 4,097 |
| n4096/f64/chunked/construct | 5,508 | 5,462–5,745 | 36,200 | 71 |
| n4096/f64/chunked/append_all | 1,185,596 | 1,183,109–1,202,576 | 4,480,518 | 8,192 |
| n4096/f64/chunked/scan | 21,079 | 20,975–21,422 | 0 | 0 |
| n4096/f64/chunked/update_snapshot | 410.9 | 402.9–438.9 | 2,304 | 2 |
| n4096/f64/chunked/host_boxed_copy | 59,286 | 57,195–62,072 | 98,304 | 4,097 |
