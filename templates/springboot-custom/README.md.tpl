# {{ .ProjectName }}

由 zerok 的 `springboot-custom` 模板生成，使用 Java 17、Spring Boot 4.2.1 和 Maven。

## 项目结构

```text
{{ .ProjectName }}/
├── AGENTS.md
├── pom.xml
└── src/main/
    ├── java/{{ .GroupPath }}/Application.java
    └── resources/application.yml
```

模板预置 Spring Web MVC、Validation 和 Lombok，不包含测试目录，也不包含 Maven Wrapper。

## 构建与运行

```powershell
mvn clean package
java -jar target/{{ .ProjectSlug }}.jar
```

服务默认监听 `8080` 端口，可在 `src/main/resources/application.yml` 中调整。
