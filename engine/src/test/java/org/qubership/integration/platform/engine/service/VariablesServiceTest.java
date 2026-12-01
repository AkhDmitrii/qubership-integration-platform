package org.qubership.integration.platform.engine.service;

import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.qubership.integration.platform.engine.configuration.NamespaceProvider;
import org.qubership.integration.platform.engine.kubernetes.KubeOperator;
import org.springframework.context.ApplicationEventPublisher;

import java.util.HashMap;
import java.util.Map;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.mockito.Mockito.when;

@ExtendWith(MockitoExtension.class)
class VariablesServiceTest {

    private VariablesService service;

    @Mock
    private ApplicationEventPublisher applicationEventPublisher;
    @Mock
    private KubeOperator operator;
    @Mock
    private NamespaceProvider namespaceProvider;

    @BeforeEach
    void setUp() {
        service = new VariablesService(
            applicationEventPublisher,
            operator,
            namespaceProvider,
            "variables",
            "default-secret",
            false);
        when(namespaceProvider.getNamespace()).thenReturn("namespace-a");
    }

    @Test
    void shouldPreserveVariableReferencesInsideVariableValues() {
        service.updateCommonVariables(new HashMap<>(Map.of("A", "value", "B", "some-#{A}")));

        assertEquals("some-#{A}", service.injectVariables("#{B}"));
        assertEquals("value", service.injectVariables("#{A}"));
    }

    @Test
    void shouldPreserveNestedReferencesWhenEscapingVariableValues() {
        service.updateCommonVariables(new HashMap<>(Map.of("A", "<tag&>", "B", "some-#{A}")));

        assertEquals("body=some-#{A}", service.injectVariables("body=#{B}", true));
    }

    @Test
    void shouldEscapeDirectReferencesWhenVariableValuesContainReferences() {
        service.updateCommonVariables(new HashMap<>(Map.of("A", "<tag&>", "B", "some-#{A}")));

        assertEquals("body=&lt;tag&amp;&gt;", service.injectVariables("body=#{A}", true));
    }

    @Test
    void shouldUseDefaultValueWhenVariableIsMissing() {
        service.updateCommonVariables(new HashMap<>());

        assertEquals("fallback", service.injectVariables("#{missing:-fallback}"));
    }
}
