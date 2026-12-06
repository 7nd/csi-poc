# Развёртывание

Храните [CSI-манифесты](csi/README.md) и [хостовый dataplane](dataplane/README.md) отдельно. Перед E2E зафиксируйте Kubernetes, KubeVirt, ядро Linux, CSI sidecars, topology и используемый NBD-тракт. Образы и контекст кластера задаются явно при запуске. Каркас не содержит готового развёртывания.
