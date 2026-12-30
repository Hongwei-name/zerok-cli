# {{ .ProjectName }}

由 zerok 的 `maven-custom` 模板生成的 Java 17 Maven 工程。

## 目录结构

```text
{{ .ProjectName }}/
├── pom.xml
└── src/main/java/{{ .GroupPath }}/Application.java
```

模板只包含主代码和 Maven 配置，不生成测试模块，也不包含 `.mvn` 或 `.maven` 目录。

## 构建与运行

```powershell
mvn clean package
java -jar target/{{ .ProjectSlug }}.jar
```

控制台会输出 `Hello from {{ .ProjectName }}!`。可在 `pom.xml` 中调整 Java 版本、依赖和插件，
在 `src/main/java/{{ .GroupPath }}` 下继续添加业务代码。
