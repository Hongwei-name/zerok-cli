package {{ .GroupID }};

import org.springframework.http.CacheControl;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class HealthController {
    @GetMapping("/api/health")
    public ResponseEntity<HealthVO> health() {
        return ResponseEntity.ok()
            .cacheControl(CacheControl.noStore())
            .body(new HealthVO("ok", "{{ .ProjectName }}"));
    }

    public record HealthVO(String status, String project) {}
}
