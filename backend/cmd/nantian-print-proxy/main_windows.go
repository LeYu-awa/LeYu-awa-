//go:build windows

package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

type rawPrintRequest struct {
	PrinterName string `json:"printerName"`
	JobName     string `json:"jobName"`
	Text        string `json:"text"`
	DataBase64  string `json:"dataBase64"`
	Encoding    string `json:"encoding"`
}

type docInfo1 struct {
	pDocName    *uint16
	pOutputFile *uint16
	pDatatype   *uint16
}

type printerInfo4 struct {
	pPrinterName *uint16
	pServerName  *uint16
	attributes   uint32
}

const (
	printerEnumLocal       = 0x00000002
	printerEnumConnections = 0x00000004
)

var (
	winspool              = syscall.NewLazyDLL("winspool.drv")
	procOpenPrinter       = winspool.NewProc("OpenPrinterW")
	procClosePrinter      = winspool.NewProc("ClosePrinter")
	procStartDocPrinter   = winspool.NewProc("StartDocPrinterW")
	procEndDocPrinter     = winspool.NewProc("EndDocPrinter")
	procStartPagePrinter  = winspool.NewProc("StartPagePrinter")
	procEndPagePrinter    = winspool.NewProc("EndPagePrinter")
	procWritePrinter      = winspool.NewProc("WritePrinter")
	procGetDefaultPrinter = winspool.NewProc("GetDefaultPrinterW")
	procEnumPrinters      = winspool.NewProc("EnumPrintersW")
)

func main() {
	addr := strings.TrimSpace(os.Getenv("NANTIAN_PRINT_PROXY_ADDR"))
	if addr == "" {
		addr = "127.0.0.1:51770"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/printers", handlePrinters)
	mux.HandleFunc("/print/raw", handlePrintRaw)

	log.Printf("南天RAW打印代理已启动：http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, withCORS(mux)))
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"message": "仅支持GET"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "service": "nantian-raw-print-proxy"})
}

func handlePrinters(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"message": "仅支持GET"})
		return
	}

	defaultPrinter, err := getDefaultPrinterName()
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "defaultPrinter": "", "printers": []string{}})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "defaultPrinter": defaultPrinter, "printers": []string{defaultPrinter}})
}

func handlePrintRaw(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"message": "仅支持POST"})
		return
	}

	var req rawPrintRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20))
	if err := decoder.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"message": "打印请求格式错误"})
		return
	}

	printerName, err := resolvePrinterName(req.PrinterName)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"message": err.Error()})
		return
	}

	jobName := strings.TrimSpace(req.JobName)
	if jobName == "" {
		jobName = "ERP南天A5横向派工单"
	}

	data, err := buildRawBytes(req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"message": err.Error()})
		return
	}
	if len(data) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"message": "RAW打印内容为空"})
		return
	}

	if err := writeRawToPrinter(printerName, jobName, data); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"message": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "printerName": printerName, "jobName": jobName, "bytes": len(data)})
}

func buildRawBytes(req rawPrintRequest) ([]byte, error) {
	if strings.TrimSpace(req.DataBase64) != "" {
		return base64.StdEncoding.DecodeString(req.DataBase64)
	}

	encodingName := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(req.Encoding), "-", ""))
	if encodingName == "" {
		encodingName = "GB18030"
	}

	switch encodingName {
	case "GB18030", "GBK":
		var buf bytes.Buffer
		writer := transform.NewWriter(&buf, simplifiedchinese.GB18030.NewEncoder())
		if _, err := writer.Write([]byte(req.Text)); err != nil {
			_ = writer.Close()
			return nil, fmt.Errorf("GB18030编码失败：%w", err)
		}
		if err := writer.Close(); err != nil {
			return nil, fmt.Errorf("GB18030编码失败：%w", err)
		}
		return buf.Bytes(), nil
	case "UTF8":
		return []byte(req.Text), nil
	default:
		return nil, fmt.Errorf("不支持的RAW编码：%s", req.Encoding)
	}
}

func enumPrinterNames() ([]string, error) {
	flags := uintptr(printerEnumLocal | printerEnumConnections)
	var needed uint32
	var returned uint32
	procEnumPrinters.Call(flags, 0, 4, 0, 0, uintptr(unsafe.Pointer(&needed)), uintptr(unsafe.Pointer(&returned)))
	if needed == 0 {
		return []string{}, fmt.Errorf("Windows未枚举到可用打印机")
	}

	buf := make([]byte, needed)
	r1, _, callErr := procEnumPrinters.Call(
		flags,
		0,
		4,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(needed),
		uintptr(unsafe.Pointer(&needed)),
		uintptr(unsafe.Pointer(&returned)),
	)
	if r1 == 0 {
		return []string{}, fmt.Errorf("枚举Windows打印机失败：%w", callErr)
	}

	printers := make([]string, 0, returned)
	infoSize := unsafe.Sizeof(printerInfo4{})
	for index := uint32(0); index < returned; index++ {
		info := (*printerInfo4)(unsafe.Pointer(uintptr(unsafe.Pointer(&buf[0])) + uintptr(index)*infoSize))
		if info.pPrinterName == nil {
			continue
		}
		name := strings.TrimSpace(utf16PtrToString(info.pPrinterName))
		if name != "" {
			printers = append(printers, name)
		}
	}
	return printers, nil
}

func utf16PtrToString(value *uint16) string {
	if value == nil {
		return ""
	}
	length := 0
	for *(*uint16)(unsafe.Pointer(uintptr(unsafe.Pointer(value)) + uintptr(length)*2)) != 0 {
		length++
	}
	buffer := unsafe.Slice(value, length)
	return syscall.UTF16ToString(buffer)
}

func selectNantianPrinter(printers []string) string {
	keywords := []string{"南天", "nantian", "24针", "24-pin", "24 pin", "针式"}
	for _, printer := range printers {
		name := strings.ToLower(printer)
		for _, keyword := range keywords {
			if strings.Contains(name, strings.ToLower(keyword)) {
				return printer
			}
		}
	}
	return ""
}

func isVirtualPrinter(printerName string) bool {
	name := strings.ToLower(printerName)
	keywords := []string{"pdf", "xps", "onenote", "fax", "document writer", "导出", "虚拟"}
	for _, keyword := range keywords {
		if strings.Contains(name, keyword) {
			return true
		}
	}
	return false
}

func containsPrinter(printers []string, target string) bool {
	for _, printer := range printers {
		if strings.EqualFold(strings.TrimSpace(printer), strings.TrimSpace(target)) {
			return true
		}
	}
	return false
}

func resolvePrinterName(requestedPrinter string) (string, error) {
	printers, enumErr := enumPrinterNames()
	requested := strings.TrimSpace(requestedPrinter)
	if requested == "" {
		requested = strings.TrimSpace(os.Getenv("NANTIAN_PRINTER_NAME"))
	}
	if requested != "" {
		if enumErr == nil && !containsPrinter(printers, requested) {
			return "", fmt.Errorf("指定打印机不存在：%s；可用打印机：%s", requested, strings.Join(printers, "、"))
		}
		if isVirtualPrinter(requested) {
			return "", fmt.Errorf("禁止将南天RAW任务发送到虚拟打印机：%s", requested)
		}
		return requested, nil
	}

	if recommended := selectNantianPrinter(printers); recommended != "" {
		return recommended, nil
	}

	defaultPrinter, defaultErr := getDefaultPrinterName()
	if defaultErr == nil && !isVirtualPrinter(defaultPrinter) {
		return defaultPrinter, nil
	}
	if enumErr != nil {
		return "", fmt.Errorf("无法枚举Windows打印机：%w", enumErr)
	}
	return "", fmt.Errorf("未找到南天针式打印机，请安装打印机后设置环境变量NANTIAN_PRINTER_NAME；当前可用打印机：%s", strings.Join(printers, "、"))
}

func getDefaultPrinterName() (string, error) {
	var needed uint32
	procGetDefaultPrinter.Call(0, uintptr(unsafe.Pointer(&needed)))
	if needed == 0 {
		return "", fmt.Errorf("未获取到Windows默认打印机")
	}

	buf := make([]uint16, needed)
	r1, _, err := procGetDefaultPrinter.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&needed)))
	if r1 == 0 {
		return "", fmt.Errorf("读取Windows默认打印机失败：%w", err)
	}
	return syscall.UTF16ToString(buf), nil
}

func writeRawToPrinter(printerName string, jobName string, data []byte) error {
	printerNamePtr, err := syscall.UTF16PtrFromString(printerName)
	if err != nil {
		return fmt.Errorf("打印机名称无效：%w", err)
	}

	var printer syscall.Handle
	r1, _, err := procOpenPrinter.Call(uintptr(unsafe.Pointer(printerNamePtr)), uintptr(unsafe.Pointer(&printer)), 0)
	if r1 == 0 {
		return fmt.Errorf("打开打印机失败[%s]：%w", printerName, err)
	}
	defer procClosePrinter.Call(uintptr(printer))

	jobNamePtr, err := syscall.UTF16PtrFromString(jobName)
	if err != nil {
		return fmt.Errorf("打印任务名称无效：%w", err)
	}
	datatypePtr, _ := syscall.UTF16PtrFromString("RAW")
	docInfo := docInfo1{pDocName: jobNamePtr, pDatatype: datatypePtr}

	docStarted := false
	pageStarted := false
	defer func() {
		if pageStarted {
			procEndPagePrinter.Call(uintptr(printer))
		}
		if docStarted {
			procEndDocPrinter.Call(uintptr(printer))
		}
	}()

	r1, _, err = procStartDocPrinter.Call(uintptr(printer), 1, uintptr(unsafe.Pointer(&docInfo)))
	if r1 == 0 {
		return fmt.Errorf("启动RAW打印任务失败：%w", err)
	}
	docStarted = true

	r1, _, err = procStartPagePrinter.Call(uintptr(printer))
	if r1 == 0 {
		return fmt.Errorf("启动打印页失败：%w", err)
	}
	pageStarted = true

	var written uint32
	r1, _, err = procWritePrinter.Call(
		uintptr(printer),
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(uint32(len(data))),
		uintptr(unsafe.Pointer(&written)),
	)
	if r1 == 0 {
		return fmt.Errorf("写入RAW打印数据失败：%w", err)
	}
	if written != uint32(len(data)) {
		return fmt.Errorf("RAW打印数据写入不完整：%d/%d", written, len(data))
	}

	procEndPagePrinter.Call(uintptr(printer))
	pageStarted = false
	procEndDocPrinter.Call(uintptr(printer))
	docStarted = false
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload map[string]any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
