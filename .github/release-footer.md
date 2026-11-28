---

### 校验下载的文件

本文件由 GitHub Actions 根据此 tag 对应的源码自动构建，构建日志可以在仓库的 Actions 页面查看。

1. 核对 SHA256，与附件 `SHA256SUMS.txt` 中的值一致即可：

   ```powershell
   Get-FileHash .\kazeusa-*.exe -Algorithm SHA256
   ```

2. 验证构建来源（需要安装 [GitHub CLI](https://cli.github.com/)）：

   ```powershell
   gh attestation verify .\kazeusa-*.exe -R futurelesswindchan/DLCtool0fwindchan
   ```

蓝奏云上的镜像与此处是同一个文件，哈希相同。
