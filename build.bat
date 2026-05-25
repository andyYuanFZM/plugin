go env -w CGO_ENABLED=0
# 本地安装了go1.26, 所以使用go1.22.12编译插件，生成chain33.exe和chain33-cli.exe
go env -w GOTOOLCHAIN=go1.22.12
go build -o chain33.exe
go build -o chain33-cli.exe github.com/33cn/plugin/cli
