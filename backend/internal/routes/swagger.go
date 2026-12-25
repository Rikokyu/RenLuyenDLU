package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const openAPIDocument = `{
  "openapi": "3.0.3",
  "info": {
    "title": "Ren Luyen DLU API",
    "version": "1.0.0",
    "description": "API đăng nhập, hồ sơ, dữ liệu quản lý và minh chứng. Để thử API bảo vệ trong Swagger, đăng nhập trước, sao chép trường token trong phản hồi rồi chọn Authorize và dán token; Swagger không tự dùng phiên đăng nhập của giao diện web. Các thao tác ghi sẽ cập nhật dữ liệu trong cơ sở dữ liệu."
  },
  "servers": [{"url": "/api/v1"}],
  "paths": {
` + reportOpenAPIPaths + `
    "/auth/login": {
      "post": {
        "tags": ["Xác thực"],
        "summary": "Đăng nhập bằng mã tài khoản",
        "requestBody": {"required": true, "content": {"application/json": {"schema": {"$ref": "#/components/schemas/LoginRequest"}}}},
        "responses": {
          "200": {"description": "Đăng nhập thành công"},
          "400": {"description": "Yêu cầu không hợp lệ"},
          "401": {"description": "Sai thông tin đăng nhập"},
          "500": {"description": "Lỗi xử lý"}
        }
      }
    },
    "/auth/google": {
      "post": {
        "tags": ["Xác thực"],
        "summary": "Đăng nhập bằng Google @dlu.edu.vn",
        "requestBody": {"required": true, "content": {"application/json": {"schema": {"$ref": "#/components/schemas/GoogleLoginRequest"}}}},
        "responses": {"200": {"description": "Đăng nhập thành công"}, "400": {"description": "Yêu cầu không hợp lệ"}, "401": {"description": "Tài khoản Google không hợp lệ"}}
      }
    },
    "/auth/me": {
      "get": {
        "tags": ["Hồ sơ"],
        "summary": "Lấy hồ sơ, điểm rèn luyện và lịch sử hoạt động của tài khoản hiện tại",
        "security": [{"BearerAuth": []}],
        "responses": {"200": {"description": "Thông tin người dùng và dữ liệu hiển thị hồ sơ"}, "401": {"description": "Chưa đăng nhập"}}
      },
      "put": {
        "tags": ["Hồ sơ"],
        "summary": "Cập nhật thông tin cá nhân của tài khoản hiện tại",
        "description": "Chỉ giảng viên chủ nhiệm và trợ lý công tác sinh viên được cập nhật hồ sơ. Họ và tên chỉ chứa chữ cái cùng dấu cách, dấu gạch nối hoặc dấu nháy; mỗi phần tối đa 100 ký tự.",
        "security": [{"BearerAuth": []}],
        "requestBody": {"required": true, "content": {"application/json": {"schema": {"type": "object", "required": ["firstName", "lastName", "gender", "birthDay", "phone"], "properties": {"firstName": {"type": "string", "maxLength": 100}, "lastName": {"type": "string", "maxLength": 100}, "gender": {"type": "string", "enum": ["Nam", "Nữ", "Khác"]}, "birthDay": {"type": "string", "format": "date"}, "birthPlace": {"type": "string"}, "phone": {"type": "string"}}}}}},
        "responses": {"200": {"description": "Hồ sơ đã được cập nhật"}, "400": {"description": "Thông tin hồ sơ không hợp lệ"}, "401": {"description": "Chưa đăng nhập"}, "403": {"description": "Vai trò không được phép cập nhật hồ sơ"}}
      }
    },
    "/auth/password": {
      "put": {
        "tags": ["Xác thực"],
        "summary": "Đổi mật khẩu và lưu vào cơ sở dữ liệu",
        "security": [{"BearerAuth": []}],
        "requestBody": {"required": true, "content": {"application/json": {"schema": {"$ref": "#/components/schemas/ChangePasswordRequest"}}}},
        "responses": {"200": {"description": "Đổi mật khẩu thành công"}, "400": {"description": "Yêu cầu không hợp lệ"}, "401": {"description": "Mật khẩu hiện tại không đúng"}}
      }
    },
    "/notifications": {
      "get": {
        "tags": ["Thông báo"],
        "summary": "Lấy thông báo đã lưu của tài khoản hiện tại",
        "security": [{"BearerAuth": []}],
        "responses": {"200": {"description": "Danh sách tối đa 30 thông báo gần nhất"}, "401": {"description": "Chưa đăng nhập"}}
      }
    },
    "/notifications/read-all": {
      "put": {
        "tags": ["Thông báo"],
        "summary": "Đánh dấu tất cả thông báo là đã đọc",
        "security": [{"BearerAuth": []}],
        "responses": {"204": {"description": "Đã cập nhật"}, "401": {"description": "Chưa đăng nhập"}}
      }
    },
    "/notifications/{id}/read": {
      "put": {
        "tags": ["Thông báo"],
        "summary": "Đánh dấu một thông báo là đã đọc",
        "security": [{"BearerAuth": []}],
        "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "integer", "format": "int64", "minimum": 1}}],
        "responses": {"204": {"description": "Đã cập nhật"}, "400": {"description": "Mã thông báo không hợp lệ"}, "404": {"description": "Không tìm thấy thông báo"}}
      }
    },
    "/activities/{id}/image": {
      "get": {
        "tags": ["Hoạt động"],
        "summary": "Lấy ảnh minh họa hoạt động",
        "security": [{"BearerAuth": []}],
        "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "integer", "format": "int64", "minimum": 1}}],
        "responses": {"200": {"description": "Ảnh hoạt động", "content": {"image/jpeg": {}, "image/png": {}, "image/gif": {}, "image/webp": {}}}, "204": {"description": "Hoạt động chưa có ảnh"}, "404": {"description": "Không tìm thấy hoạt động"}, "503": {"description": "Kho lưu trữ ảnh tạm thời không khả dụng"}}
      },
      "post": {
        "tags": ["Hoạt động"],
        "summary": "Tải ảnh minh họa hoạt động lên MinIO",
        "security": [{"BearerAuth": []}],
        "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "integer", "format": "int64", "minimum": 1}}],
        "requestBody": {"required": true, "content": {"multipart/form-data": {"schema": {"type": "object", "required": ["image"], "properties": {"image": {"type": "string", "format": "binary"}}}}}},
        "responses": {"200": {"description": "Đã lưu ảnh"}, "400": {"description": "Ảnh không hợp lệ"}, "403": {"description": "Không có quyền sửa hoạt động"}, "413": {"description": "Ảnh vượt quá 5 MB"}, "503": {"description": "Kho lưu trữ ảnh tạm thời không khả dụng"}}
      }
    },
    "/activities/{id}/attachments": {
      "get": {
        "tags": ["Hoạt động"],
        "summary": "Lấy danh sách tệp đính kèm của hoạt động",
        "security": [{"BearerAuth": []}],
        "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "integer", "format": "int64", "minimum": 1}}],
        "responses": {"200": {"description": "Danh sách tệp"}, "404": {"description": "Không tìm thấy hoạt động"}}
      },
      "post": {
        "tags": ["Hoạt động"],
        "summary": "Tải tối đa 10 tệp, mỗi tệp tối đa 20 MB, lên MinIO",
        "security": [{"BearerAuth": []}],
        "parameters": [
          {"name": "id", "in": "path", "required": true, "schema": {"type": "integer", "format": "int64", "minimum": 1}},
          {"name": "period_id", "in": "query", "required": false, "schema": {"type": "integer", "format": "int64", "minimum": 1}},
          {"name": "period_index", "in": "query", "required": false, "description": "Vị trí đợt trong hoạt động, bắt đầu từ 0; dùng khi tải tệp cho một đợt.", "schema": {"type": "integer", "minimum": 0}}
        ],
        "requestBody": {"required": true, "content": {"multipart/form-data": {"schema": {"type": "object", "required": ["files"], "properties": {"files": {"type": "array", "items": {"type": "string", "format": "binary"}}}}}}},
        "responses": {"201": {"description": "Đã lưu các tệp"}, "400": {"description": "Tệp không hợp lệ"}, "403": {"description": "Không có quyền sửa hoạt động"}, "413": {"description": "Tổng dung lượng tệp vượt giới hạn"}, "503": {"description": "Kho lưu trữ tệp tạm thời không khả dụng; không ghi metadata"}}
      }
    },
    "/activities/{id}/attachments/{attachmentID}": {
      "get": {
        "tags": ["Hoạt động"],
        "summary": "Tải một tệp đính kèm của hoạt động",
        "security": [{"BearerAuth": []}],
        "parameters": [
          {"name": "id", "in": "path", "required": true, "schema": {"type": "integer", "format": "int64", "minimum": 1}},
          {"name": "attachmentID", "in": "path", "required": true, "schema": {"type": "integer", "format": "int64", "minimum": 1}}
        ],
        "responses": {"200": {"description": "Nội dung tệp"}, "404": {"description": "Không tìm thấy tệp"}, "502": {"description": "Không thể truy cập kho lưu trữ"}}
      }
    },
    "/activities/{id}/registrations": {
      "post": {
        "tags": ["Hoạt động"],
        "summary": "Đăng ký hoạt động hoặc gửi yêu cầu chờ duyệt",
        "security": [{"BearerAuth": []}],
        "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "integer", "format": "int64", "minimum": 1}}],
        "requestBody": {"content": {"application/json": {"schema": {"type": "object", "properties": {"periodId": {"type": "integer", "format": "int64"}}}}}},
        "responses": {"201": {"description": "Đã đăng ký hoặc đã gửi yêu cầu"}, "400": {"description": "Đợt hoạt động không hợp lệ"}, "409": {"description": "Đăng ký đóng hoặc hoạt động đã đủ chỗ"}}
      },
      "get": {
        "tags": ["Hoạt động"],
        "summary": "Lấy đăng ký đang chờ duyệt (người quản lý hoạt động)",
        "security": [{"BearerAuth": []}],
        "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "integer", "format": "int64", "minimum": 1}}],
        "responses": {"200": {"description": "Danh sách đăng ký chờ duyệt"}, "403": {"description": "Không có quyền duyệt"}}
      }
    },
    "/activities/{id}/registrations/{registrationID}": {
      "put": {
        "tags": ["Hoạt động"],
        "summary": "Duyệt hoặc từ chối yêu cầu đăng ký",
        "security": [{"BearerAuth": []}],
        "parameters": [
          {"name": "id", "in": "path", "required": true, "schema": {"type": "integer", "format": "int64", "minimum": 1}},
          {"name": "registrationID", "in": "path", "required": true, "schema": {"type": "integer", "format": "int64", "minimum": 1}}
        ],
        "requestBody": {"required": true, "content": {"application/json": {"schema": {"type": "object", "required": ["status"], "properties": {"status": {"type": "integer", "enum": [1, 3], "description": "1: duyệt, 3: từ chối"}}}}}},
        "responses": {"200": {"description": "Đã cập nhật trạng thái"}, "403": {"description": "Không có quyền duyệt"}, "409": {"description": "Đăng ký không còn chờ duyệt hoặc đã hết chỗ"}}
      }
    },
    "/manager/students": {
      "get": {
        "tags": ["Quản lý"],
        "summary": "Lấy danh sách sinh viên hiển thị trong trang quản lý",
        "security": [{"BearerAuth": []}],
        "parameters": [
          {"name": "search", "in": "query", "schema": {"type": "string"}},
          {"name": "class_code", "in": "query", "schema": {"type": "string"}},
          {"name": "faculty", "in": "query", "schema": {"type": "string"}},
          {"name": "major_code", "in": "query", "schema": {"type": "string"}},
          {"name": "status", "in": "query", "schema": {"type": "string", "enum": ["STUDYING", "LEAVE", "RESERVED", "SUSPENDED", "GRADUATED", "OTHER"]}}
        ],
        "responses": {"200": {"description": "Danh sách sinh viên"}, "401": {"description": "Chưa đăng nhập"}, "403": {"description": "Không đủ quyền"}}
      },
      "post": {
        "tags": ["Quản lý"],
        "summary": "Tạo sinh viên và cập nhật dữ liệu cơ sở dữ liệu",
        "security": [{"BearerAuth": []}],
        "requestBody": {"required": true, "content": {"application/json": {"schema": {"$ref": "#/components/schemas/StudentMutation"}}}},
        "responses": {"200": {"description": "Đã lưu sinh viên"}, "400": {"description": "Dữ liệu không hợp lệ"}, "403": {"description": "Không đủ quyền"}}
      }
    },
    "/manager/students/{id}": {
      "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "string", "example": "2312660"}}],
      "put": {
        "tags": ["Quản lý"],
        "summary": "Cập nhật sinh viên trong cơ sở dữ liệu",
        "security": [{"BearerAuth": []}],
        "requestBody": {"required": true, "content": {"application/json": {"schema": {"$ref": "#/components/schemas/StudentMutation"}}}},
        "responses": {"200": {"description": "Đã lưu sinh viên"}, "400": {"description": "Dữ liệu không hợp lệ"}, "403": {"description": "Không đủ quyền"}}
      },
      "delete": {
        "tags": ["Quản lý"],
        "summary": "Xóa sinh viên",
        "security": [{"BearerAuth": []}],
        "responses": {"204": {"description": "Đã xóa"}, "400": {"description": "Mã sinh viên không hợp lệ"}, "403": {"description": "Không đủ quyền"}}
      }
    },
    "/manager/students/{id}/status": {
      "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "string", "example": "2312660"}}],
      "put": {
        "tags": ["Quản lý"],
        "summary": "Cập nhật trạng thái học vụ sinh viên",
        "security": [{"BearerAuth": []}],
        "requestBody": {"required": true, "content": {"application/json": {"schema": {"type": "object", "required": ["status"], "properties": {"status": {"type": "string", "enum": ["STUDYING", "LEAVE", "RESERVED", "SUSPENDED", "GRADUATED", "OTHER"]}}}}}},
        "responses": {"200": {"description": "Đã cập nhật trạng thái sinh viên"}, "400": {"description": "Trạng thái không hợp lệ"}, "404": {"description": "Không tìm thấy sinh viên"}}
      }
    },
    "/manager/classes": {
      "get": {
        "tags": ["Quản lý"],
        "summary": "Lấy danh sách lớp hiển thị trong trang quản lý",
        "security": [{"BearerAuth": []}],
        "responses": {"200": {"description": "Danh sách lớp"}, "401": {"description": "Chưa đăng nhập"}, "403": {"description": "Không đủ quyền"}}
      },
      "post": {
        "tags": ["Quản lý"],
        "summary": "Tạo lớp trong cơ sở dữ liệu",
        "security": [{"BearerAuth": []}],
        "requestBody": {"required": true, "content": {"application/json": {"schema": {"$ref": "#/components/schemas/ClassMutation"}}}},
        "responses": {"200": {"description": "Đã lưu lớp"}, "400": {"description": "Dữ liệu không hợp lệ"}, "403": {"description": "Không đủ quyền"}}
      }
    },
    "/manager/classes/{code}": {
      "parameters": [{"name": "code", "in": "path", "required": true, "schema": {"type": "string", "example": "MKK50A"}}],
      "put": {
        "tags": ["Quản lý"],
        "summary": "Cập nhật lớp trong cơ sở dữ liệu",
        "security": [{"BearerAuth": []}],
        "requestBody": {"required": true, "content": {"application/json": {"schema": {"$ref": "#/components/schemas/ClassMutation"}}}},
        "responses": {"200": {"description": "Đã lưu lớp"}, "400": {"description": "Dữ liệu không hợp lệ"}, "403": {"description": "Không đủ quyền"}}
      },
      "delete": {
        "tags": ["Quản lý"],
        "summary": "Xóa lớp",
        "security": [{"BearerAuth": []}],
        "responses": {"204": {"description": "Đã xóa"}, "400": {"description": "Dữ liệu không hợp lệ"}, "403": {"description": "Không đủ quyền"}}
      }
    },
    "/manager/accounts": {
      "get": {
        "tags": ["Quản lý"],
        "summary": "Admin: lấy danh sách tài khoản hiển thị trong trang quản lý",
        "security": [{"BearerAuth": []}],
        "responses": {"200": {"description": "Danh sách tài khoản"}, "401": {"description": "Chưa đăng nhập"}, "403": {"description": "Không đủ quyền"}}
      },
      "post": {
        "tags": ["Quản lý"],
        "summary": "Admin: tạo tài khoản trong cơ sở dữ liệu (không phải đăng ký công khai)",
        "security": [{"BearerAuth": []}],
        "requestBody": {"required": true, "content": {"application/json": {"schema": {"$ref": "#/components/schemas/AccountMutation"}}}},
        "responses": {"200": {"description": "Đã lưu tài khoản"}, "400": {"description": "Dữ liệu không hợp lệ"}, "403": {"description": "Không đủ quyền"}}
      }
    },
    "/manager/accounts/{id}": {
      "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "integer", "format": "int64"}}],
      "put": {
        "tags": ["Quản lý"],
        "summary": "Admin: cập nhật tài khoản trong cơ sở dữ liệu",
        "security": [{"BearerAuth": []}],
        "requestBody": {"required": true, "content": {"application/json": {"schema": {"$ref": "#/components/schemas/AccountMutation"}}}},
        "responses": {"200": {"description": "Đã lưu tài khoản"}, "400": {"description": "Dữ liệu không hợp lệ"}, "403": {"description": "Không đủ quyền"}}
      },
      "delete": {
        "tags": ["Quản lý"],
        "summary": "Admin: xóa tài khoản",
        "security": [{"BearerAuth": []}],
        "responses": {"204": {"description": "Đã xóa"}, "400": {"description": "Mã tài khoản không hợp lệ"}, "403": {"description": "Không đủ quyền"}}
      }
    },
    "/manager/accounts/{id}/reset-password": {
      "post": {
        "tags": ["Quản lý"],
        "summary": "Admin: đặt lại mật khẩu về mặc định DLU@2026",
        "security": [{"BearerAuth": []}],
        "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "integer", "format": "int64"}}],
        "responses": {"200": {"description": "Đã đặt lại mật khẩu mặc định"}, "400": {"description": "Mã tài khoản không hợp lệ"}, "403": {"description": "Không đủ quyền"}}
      }
    },
    "/manager/roles": {
      "get": {
        "tags": ["Quản lý"],
        "summary": "Admin: lấy danh sách vai trò dùng trong biểu mẫu quản lý",
        "security": [{"BearerAuth": []}],
        "responses": {"200": {"description": "Danh sách vai trò"}, "401": {"description": "Chưa đăng nhập"}, "403": {"description": "Không đủ quyền"}}
      }
    },
    "/manager/faculties": {
      "get": {
        "tags": ["Quản lý"],
        "summary": "Admin: lấy danh sách khoa để phân công trợ lý công tác sinh viên",
        "security": [{"BearerAuth": []}],
        "responses": {"200": {"description": "Danh sách khoa đang hoạt động"}, "401": {"description": "Chưa đăng nhập"}, "403": {"description": "Không đủ quyền"}}
      }
    },
    "/student-evidences": {
      "post": {
        "tags": ["Minh chứng"],
        "summary": "Nộp ảnh minh chứng cho hoạt động đã đăng ký",
        "security": [{"BearerAuth": []}],
        "requestBody": {
          "required": true,
          "content": {
            "multipart/form-data": {
              "schema": {
                "type": "object",
                "required": ["registration_id", "request_key", "file"],
                "properties": {
                  "registration_id": {"type": "integer", "format": "int64", "minimum": 1},
                  "request_key": {"type": "string"},
                  "file": {"type": "array", "minItems": 1, "maxItems": 5, "items": {"type": "string", "format": "binary"}, "description": "Mỗi ảnh JPG/PNG tối đa 5 MB và 20 megapixel"}
                }
              }
            }
          }
        },
        "responses": {
          "201": {"description": "Đã lưu minh chứng"},
          "400": {"description": "Ảnh hoặc dữ liệu không hợp lệ"},
          "404": {"description": "Hoạt động không thuộc danh sách đăng ký"},
          "409": {"description": "Request key đã được dùng cho dữ liệu khác"},
          "500": {"description": "Không thể lưu minh chứng"}
        }
      }
    },
    "/evidences": {
      "get": {
        "tags": ["Minh chứng"],
        "summary": "Lấy danh sách minh chứng hiển thị trên màn hình, hỗ trợ bộ lọc",
        "security": [{"BearerAuth": []}],
        "parameters": [
          {"name": "search", "in": "query", "schema": {"type": "string"}},
          {"name": "status", "in": "query", "schema": {"type": "integer", "description": "1: đã duyệt, 2: từ chối; các trạng thái khác tùy dữ liệu"}},
          {"name": "faculty_id", "in": "query", "schema": {"type": "integer", "format": "int64"}},
          {"name": "major_id", "in": "query", "schema": {"type": "integer", "format": "int64"}},
          {"name": "class_id", "in": "query", "schema": {"type": "integer", "format": "int64"}},
          {"name": "from_date", "in": "query", "schema": {"type": "string", "format": "date"}},
          {"name": "to_date", "in": "query", "schema": {"type": "string", "format": "date"}}
        ],
        "responses": {"200": {"description": "Danh sách minh chứng"}, "400": {"description": "Bộ lọc không hợp lệ"}, "401": {"description": "Chưa đăng nhập"}, "403": {"description": "Không đủ quyền"}}
      },
      "post": {
        "tags": ["Minh chứng"],
        "summary": "Sinh viên nộp minh chứng ảnh trong thời gian hoạt động diễn ra",
        "security": [{"BearerAuth": []}],
        "requestBody": {"required": true, "content": {"application/json": {"schema": {"$ref": "#/components/schemas/EvidenceSubmitMutation"}}}},
        "responses": {"201": {"description": "Đã nộp minh chứng"}, "400": {"description": "Dữ liệu ảnh không hợp lệ"}, "403": {"description": "Không có đăng ký đang hoạt động"}, "409": {"description": "Hoạt động chưa bắt đầu hoặc đã kết thúc"}}
      }
    },
    "/evidences/stats": {
      "get": {
        "tags": ["Minh chứng"],
        "summary": "Lấy số liệu thống kê minh chứng hiển thị trên trang",
        "security": [{"BearerAuth": []}],
        "responses": {"200": {"description": "Tổng số, chờ duyệt, đã duyệt và từ chối"}, "401": {"description": "Chưa đăng nhập"}, "403": {"description": "Không đủ quyền"}}
      }
    },
    "/evidences/filters": {
      "get": {
        "tags": ["Minh chứng"],
        "summary": "Lấy các lựa chọn bộ lọc khoa, ngành và lớp",
        "security": [{"BearerAuth": []}],
        "responses": {"200": {"description": "Tùy chọn bộ lọc"}, "401": {"description": "Chưa đăng nhập"}, "403": {"description": "Không đủ quyền"}}
      }
    },
    "/evidences/detail": {
      "get": {
        "tags": ["Minh chứng"],
        "summary": "Lấy dữ liệu chi tiết minh chứng",
        "security": [{"BearerAuth": []}],
        "parameters": [{"name": "evidence_id", "in": "query", "required": true, "schema": {"type": "integer", "format": "int64", "minimum": 1}}],
        "responses": {"200": {"description": "Chi tiết minh chứng"}, "400": {"description": "Mã minh chứng không hợp lệ"}, "404": {"description": "Không tìm thấy"}, "403": {"description": "Không đủ quyền"}}
      }
    },
    "/evidences/activity/{id}": {
      "get": {
        "tags": ["Minh chứng"],
        "summary": "Sinh viên xem minh chứng của chính mình sau khi hoạt động kết thúc",
        "security": [{"BearerAuth": []}],
        "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "integer", "format": "int64", "minimum": 1}}],
        "responses": {"200": {"description": "Minh chứng cá nhân"}, "404": {"description": "Chưa có minh chứng hoặc hoạt động chưa kết thúc"}}
      }
    },
    "/evidences/status": {
      "put": {
        "tags": ["Minh chứng"],
        "summary": "Cập nhật trạng thái minh chứng và lưu vào cơ sở dữ liệu",
        "security": [{"BearerAuth": []}],
        "requestBody": {"required": true, "content": {"application/json": {"schema": {"$ref": "#/components/schemas/EvidenceStatusMutation"}}}},
        "responses": {"200": {"description": "Đã cập nhật trạng thái"}, "400": {"description": "Dữ liệu hoặc trạng thái không hợp lệ"}, "403": {"description": "Không đủ quyền"}}
      }
    },
    "/evidences/approve": {
      "put": {
        "tags": ["Minh chứng"],
        "summary": "Duyệt danh sách minh chứng và lưu vào cơ sở dữ liệu",
        "security": [{"BearerAuth": []}],
        "requestBody": {"required": true, "content": {"application/json": {"schema": {"$ref": "#/components/schemas/EvidenceApproveMutation"}}}},
        "responses": {"200": {"description": "Đã duyệt danh sách; phản hồi gồm số bản ghi cập nhật"}, "400": {"description": "Danh sách không hợp lệ"}, "403": {"description": "Không đủ quyền"}}
      }
    },
    "/dashboard/overview": {
      "get": {
        "tags": ["Dashboard"],
        "summary": "Lấy chỉ số tham gia, hoàn thành và biểu đồ theo phạm vi được phân quyền",
        "security": [{"BearerAuth": []}],
        "responses": {"200": {"description": "Số liệu tổng quan và hoạt động trong phạm vi"}, "401": {"description": "Chưa đăng nhập"}, "403": {"description": "Không đủ quyền"}}
      }
    }
  },
  "components": {
    "securitySchemes": {"BearerAuth": {"type": "http", "scheme": "bearer", "bearerFormat": "JWT"}},
    "schemas": {
      "LoginRequest": {"type": "object", "required": ["username", "password"], "properties": {"username": {"type": "string", "example": "2312610"}, "password": {"type": "string", "example": "DLU@2026"}}},
      "GoogleLoginRequest": {"type": "object", "required": ["credential"], "properties": {"credential": {"type": "string", "description": "Google Identity Services ID token"}}},
      "ChangePasswordRequest": {"type": "object", "required": ["oldPassword", "newPassword"], "properties": {"oldPassword": {"type": "string"}, "newPassword": {"type": "string", "minLength": 8}}},
      "StudentMutation": {"type": "object", "properties": {"studentId": {"type": "string", "pattern": "^(?=.*[A-Za-z])(?=.*[0-9])[A-Za-z0-9]{8}$", "example": "2346A001"}, "email": {"type": "string"}, "classCode": {"type": "string", "example": "MKK50A"}, "faculty": {"type": "string"}, "gender": {"type": "string"}, "birthDay": {"type": "string", "example": "2005-01-15"}, "firstName": {"type": "string"}, "lastName": {"type": "string"}, "studentName": {"type": "string"}, "isInClass": {"type": "boolean"}, "birthPlace": {"type": "string"}, "phone": {"type": "string"}, "classRoleId": {"type": "integer"}, "studyProgramId": {"type": "string"}, "permanentResidence": {"type": "string"}, "hometownCountry": {"type": "string"}, "hometownProvince": {"type": "string"}, "hometownCity": {"type": "string"}, "hometownAddress": {"type": "string"}}},
      "ClassMutation": {"type": "object", "properties": {"code": {"type": "string", "example": "MKK50A"}, "faculty": {"type": "string"}, "academicYear": {"type": "string"}}},
      "AccountMutation": {"type": "object", "properties": {"name": {"type": "string"}, "username": {"type": "string"}, "email": {"type": "string"}, "password": {"type": "string", "description": "Không gửi để giữ nguyên mật khẩu khi cập nhật"}, "gender": {"type": "string"}, "birthDay": {"type": "string"}, "phone": {"type": "string"}, "roleCode": {"type": "string"}, "unit": {"type": "string"}, "classCode": {"type": "string"}, "position": {"type": "string"}, "active": {"type": "boolean"}}},
      "EvidenceStatusMutation": {"type": "object", "required": ["evidence_id", "status"], "properties": {"evidence_id": {"type": "integer", "format": "int64", "minimum": 1}, "status": {"type": "integer", "enum": [1, 2, 3], "description": "1: duyệt, 2: từ chối, 3: yêu cầu bổ sung"}, "rejection_reason": {"type": "string", "maxLength": 1000, "description": "Bắt buộc khi từ chối hoặc yêu cầu bổ sung"}}},
      "EvidenceApproveMutation": {"type": "object", "required": ["evidence_ids"], "properties": {"evidence_ids": {"type": "array", "minItems": 1, "items": {"type": "integer", "format": "int64", "minimum": 1}}}}
      ,"EvidenceSubmitMutation": {"type": "object", "required": ["activityId", "data"], "properties": {"activityId": {"type": "integer", "format": "int64", "minimum": 1}, "data": {"type": "string", "description": "Data URL ảnh JPEG hoặc PNG, tối đa 5 MB"}}}
    }
  }
}`

const swaggerUI = `<!doctype html>
<html lang="vi">
  <head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Swagger UI - Ren Luyen DLU API</title>
    <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
  </head>
  <body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
    <script>SwaggerUIBundle({url: "/swagger/openapi.json", dom_id: "#swagger-ui", persistAuthorization: true});</script>
  </body>
</html>`

func MapSwaggerRoutes(r *gin.Engine) {
	r.GET("/swagger", showSwaggerUI)
	r.GET("/swagger/", showSwaggerUI)
	r.GET("/swagger/index.html", showSwaggerUI)
	r.GET("/swagger/openapi.json", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/json; charset=utf-8", []byte(openAPIDocument))
	})
}

func showSwaggerUI(c *gin.Context) {
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(swaggerUI))
}
