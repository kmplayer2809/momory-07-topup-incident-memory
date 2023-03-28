# Topup demo

Luồng nạp tiền vào ví qua ngân hàng liên kết (demo cho MoMory): nhận lệnh nạp, gọi ngân hàng Y trừ tiền, chờ
callback kết quả, cộng tiền vào ví.

> **MoMory · case 07: trí nhớ sự cố.** Lịch sử repo (commit, PR, issue) là hư cấu. Năm 2024, ngân hàng Y bảo trì
> không báo trước làm nạp tiền treo (INC-2024-027) nên đội thêm circuit breaker `callback/breaker.ini`; hai tháng sau
> breaker không mở lần nào vì `failure_threshold = 20` (INC-2024-033) nên phải hạ về 5. Giờ có bug "breaker mở nhầm
> khi mạng chập chờn" và ai đó muốn nâng ngưỡng lại.
>
> - Mở PR từ nhánh `demo/threshold-20` (đổi `failure_threshold` 5 → 20 trong mục `[bank_y]` của
>   `callback/breaker.ini`): MoMory comment liệt kê INC-2024-027 và INC-2024-033 cùng người nên hỏi.
> - Hỏi "Tại sao": "Lần trước breaker ngân hàng Y không mở thì ai xử lý, làm gì?" → câu trả lời trích
>   INC-2024-033, đường đi graph có `handled_by` tới `khoa.pham` và `an.do`.
>
> MoMory chỉ cảnh báo, không duyệt hay chặn PR.

| Module | Nội dung |
| --- | --- |
| `topup` | nhận lệnh nạp, gọi ngân hàng Y trừ tiền tài khoản liên kết |
| `callback` | nhận callback kết quả từ ngân hàng, chờ callback, circuit breaker |
| `wallet` | cộng tiền, số dư, lịch sử ví |
