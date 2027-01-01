.PHONY: all build clean linux build-clitool build-mcptool linux-clitool linux-mcptool build-zhcn build-en

BIN_DIR := bin
STRIP := -ldflags "-s -w"

all: build

build: build-markdown2pdf build-docx2markdown build-zhcn build-en build-mcptool

linux: linux-clitool linux-mcptool

# $(call cli,target,dir,bin,linux_bin,flags,build_env)
define cli
.PHONY: build-$(1) linux-$(1)
build-$(1):
	@echo "Building $(3)..."
	@mkdir -p $(BIN_DIR)/clitool
	$(6) go -C $(2) build $(5) -o $$$$(pwd)/$(BIN_DIR)/clitool/$(3) .
linux-$(1):
	@echo "Building $(4) for Linux..."
	@mkdir -p $(BIN_DIR)/clitool
	GOOS=linux GOARCH=amd64 go -C $(2) build $(5) -o $$$$(pwd)/$(BIN_DIR)/clitool/$(4)-linux .
endef

$(eval $(call cli,markdown2pdf,clitool/markdown2pdf,markdown2pdf,markdown2pdf,))
$(eval $(call cli,docx2markdown,clitool/docx2markdown,docx2markdown,docx2markdown,$(STRIP)))
$(eval $(call cli,sshman,clitool/ssh_config_manage,sshman,sshman,$(STRIP)))
$(eval $(call cli,viewcsv_xlsx,clitool/viewcsv_xlsx,viewcsv_xlsx,viewcsv_xlsx,$(STRIP)))
$(eval $(call cli,occonfig,clitool/opencode_config,occonfig,occonfig,$(STRIP)))
$(eval $(call cli,shellman,clitool/shell_rc_manage,shellman,shellman,$(STRIP)))
$(eval $(call cli,ansibleman,clitool/ansible_inventory,ansibleman,ansiman,$(STRIP)))
$(eval $(call cli,hosts_manage,clitool/hosts_manage,hosts_manage,hosts_manage,$(STRIP),GOOS=linux GOARCH=amd64))
$(eval $(call cli,mtlsproxy,clitool/mtls_proxy,mtlsproxy,mtlsproxy,$(STRIP)))

.PHONY: linux-ansiman linux-ansiman-en
linux-ansiman: linux-ansibleman
linux-ansiman-en: linux-ansibleman-en

# $(call i18n,tool_target,dir,bin,en_ldflags,build_env)
define i18n
.PHONY: build-$(1)-en linux-$(1)-en
build-$(1)-en:
	@echo "Building $(3)-en..."
	@mkdir -p $(BIN_DIR)/clitool
	$(5) go -C $(2) build $(4) -o $$$$(pwd)/$(BIN_DIR)/clitool/$(3)-en .
linux-$(1)-en:
	@echo "Building $(3)-en for Linux..."
	@mkdir -p $(BIN_DIR)/clitool
	GOOS=linux GOARCH=amd64 go -C $(2) build $(4) -o $$$$(pwd)/$(BIN_DIR)/clitool/$(3)-en-linux .
endef

$(eval $(call i18n,sshman,clitool/ssh_config_manage,sshman,-ldflags "-s -w -X main.lang=en -X sshconfig-manage/internal/sshconfig.lang=en"))
$(eval $(call i18n,viewcsv_xlsx,clitool/viewcsv_xlsx,viewcsv_xlsx,-ldflags "-s -w -X main.lang=en -X viewcsv_xlsx/internal/tableview.lang=en"))
$(eval $(call i18n,occonfig,clitool/opencode_config,occonfig,-ldflags "-s -w -X main.lang=en -X occonfig/internal/opencode.lang=en -X occonfig/internal/skill.lang=en"))
$(eval $(call i18n,shellman,clitool/shell_rc_manage,shellman,-ldflags "-s -w -X main.lang=en"))
$(eval $(call i18n,ansibleman,clitool/ansible_inventory,ansibleman,-ldflags "-s -w -X main.lang=en -X ansiman/internal/inventory.lang=en"))
$(eval $(call i18n,hosts_manage,clitool/hosts_manage,hosts_manage,-ldflags "-s -w -X main.lang=en -X hosts-manage/internal/hosts.lang=en",GOOS=linux GOARCH=amd64))
$(eval $(call i18n,mtlsproxy,clitool/mtls_proxy,mtlsproxy,-ldflags "-s -w -X main.lang=en -X mtlsproxy/internal/mtls.lang=en"))

build-zhcn: build-sshman build-viewcsv_xlsx build-occonfig build-shellman build-ansibleman build-hosts_manage build-mtlsproxy

build-en: build-sshman-en build-viewcsv_xlsx-en build-occonfig-en build-shellman-en build-ansibleman-en build-hosts_manage-en build-mtlsproxy-en

build-clitool: build-markdown2pdf build-docx2markdown build-sshman build-viewcsv_xlsx build-occonfig build-shellman build-ansibleman build-hosts_manage build-mtlsproxy

linux-clitool: linux-markdown2pdf linux-docx2markdown linux-sshman linux-viewcsv_xlsx linux-occonfig linux-shellman linux-ansiman linux-hosts_manage linux-mtlsproxy \
	linux-sshman-en linux-viewcsv_xlsx-en linux-occonfig-en linux-shellman-en linux-ansibleman-en linux-hosts_manage-en linux-mtlsproxy-en

# $(call mcp,target,pkg)
define mcp
.PHONY: build-$(1) linux-$(1)
build-$(1):
	@echo "Building $(1)..."
	@mkdir -p $(BIN_DIR)/mcptool
	go -C mcptool build -o $$$$(pwd)/$(BIN_DIR)/mcptool/$(1) $(2)
linux-$(1):
	@echo "Building $(1) for Linux..."
	@mkdir -p $(BIN_DIR)/mcptool
	GOOS=linux GOARCH=amd64 go -C mcptool build -o $$$$(pwd)/$(BIN_DIR)/mcptool/$(1)-linux $(2)
endef

$(eval $(call mcp,sshtool,./cmd/sshtool/))
$(eval $(call mcp,notifytool,./cmd/notifytool/))

build-mcptool: build-sshtool build-notifytool

linux-mcptool: linux-sshtool linux-notifytool

clean:
	rm -rf $(BIN_DIR)/*
