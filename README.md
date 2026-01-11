Cài đặt

giải nén để ra file ad_data.csv trong thư mục gốc.

🚀 How to Run the Program
Chạy trực tiếp với Go
Sử dụng các flag để cấu hình đường dẫn đầu vào và đầu ra:

```Bash

go run main.go --input ad_data.csv --output results/
```
Chạy bằng Docker

```Bash

docker build -t go-aggregator .
```
```Bash
docker run -v ${PWD}/results:/app/results go-aggregator --input ad_data.csv --output /app/results
```
nếu không chạy trên mac thì thử chạy: docker run -v $(pwd)/results:/app/results go-aggregator --input ad_data.csv --output /app/results

📚 Libraries Used
Dự án ưu tiên sử dụng các thư viện tiêu chuẩn (Standard Library) của Go để đảm bảo tốc độ và sự gọn nhẹ:

encoding/csv: Đọc và ghi tệp CSV.

bufio: Tối ưu hóa việc đọc/ghi dữ liệu thông qua bộ đệm (Buffer).

runtime: Thu thập các chỉ số benchmark về bộ nhớ.

sort / slices: Sắp xếp dữ liệu.

📊 Performance Analysis (1GB File)
Peak Memory Usage

Alloc (Current Heap): ~2 MiB (Dữ liệu rác được dọn dẹp liên tục).

TotalAlloc (Life span): ~955 MiB (Tổng lượng bộ nhớ cấp phát trong toàn bộ quá trình xử lý, thấp hơn dung lượng file thực tế).

Sys (From OS): ~10 - 15 MiB (Lượng RAM thực tế hệ điều hành cấp cho ứng dụng).

GC Cycles: ~361 (Số lần dọn rác, đã được tối ưu hóa để giảm áp lực cho CPU).