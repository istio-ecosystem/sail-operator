# API Reference

## Packages
- [sailoperator.io/v1](#sailoperatoriov1)
- [sailoperator.io/v1alpha1](#sailoperatoriov1alpha1)


## sailoperator.io/v1

package v1 contains API Schema definitions for the sailoperator.io v1 API group

### Resource Types
- [Istio](#istio-v1)
- [IstioCNI](#istiocni-v1)
- [IstioCNIList](#istiocnilist-v1)
- [IstioList](#istiolist-v1)
- [IstioRevision](#istiorevision-v1)
- [IstioRevisionList](#istiorevisionlist-v1)
- [IstioRevisionTag](#istiorevisiontag-v1)
- [IstioRevisionTagList](#istiorevisiontaglist-v1)
- [ZTunnel](#ztunnel-v1)
- [ZTunnelList](#ztunnellist-v1)



#### Agentgateway







_Appears in:_
- [GlobalConfig](#globalconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `image` _string_ |  |  |  |


#### ArchConfig



ArchConfig specifies the pod scheduling target architecture(amd64, ppc64le, s390x, arm64)
for all the Istio control plane components.



_Appears in:_
- [GlobalConfig](#globalconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `amd64` _integer_ | Sets pod scheduling weight for amd64 arch |  |  |
| `ppc64le` _integer_ | Sets pod scheduling weight for ppc64le arch. |  |  |
| `s390x` _integer_ | Sets pod scheduling weight for s390x arch. |  |  |
| `arm64` _integer_ | Sets pod scheduling weight for arm64 arch. |  |  |


#### AuthenticationPolicy

_Underlying type:_ _string_

AuthenticationPolicy defines how the proxy is authenticated when it connects to the control plane.
It can be set for two different scopes, mesh-wide or set on a per-pod basis using the ProxyConfig annotation.
Mesh policy cannot be INHERIT.

_Validation:_
- Enum: [NONE MUTUAL_TLS INHERIT]

_Appears in:_
- [MeshConfigProxyConfig](#meshconfigproxyconfig)

| Field | Description |
| --- | --- |
| `NONE` | Do not encrypt proxy to control plane traffic.  |
| `MUTUAL_TLS` | Proxy to control plane traffic is wrapped into mutual TLS connections.  |
| `INHERIT` | Use the policy defined by the parent scope. Should not be used for mesh policy.  |


#### BaseConfig







_Appears in:_
- [Values](#values)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `excludedCRDs` _string array_ | CRDs to exclude. Requires `enableCRDTemplates` |  |  |
| `validationURL` _string_ | URL to use for validating webhook. |  |  |
| `validationCABundle` _string_ | validation webhook CA bundle |  |  |
| `validationFailurePolicy` _string_ | Failure policy for the validation webhook. Defaults to `Ignore` on install, and is left unset on upgrade so the value set at runtime by the webhook controller is kept. |  |  |


#### CNIAmbientConfig







_Appears in:_
- [CNIConfig](#cniconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Controls whether ambient redirection is enabled |  |  |
| `configDir` _string_ | The directory path containing the configuration files for Ambient. Defaults to /etc/ambient-config. |  |  |
| `dnsCapture` _boolean_ | If enabled, and ambient is enabled, DNS redirection will be enabled. |  |  |
| `ipv6` _boolean_ | UNSTABLE: If enabled, and ambient is enabled, enables ipv6 support |  |  |
| `reconcileIptablesOnStartup` _boolean_ | If enabled, and ambient is enabled, iptables reconciliation will be enabled. |  |  |
| `enablementSelectors` _[CNIAmbientEnablementSelector](#cniambientenablementselector) array_ | If ambient is enabled, these selectors are used to identify the ambient-enabled pods. |  |  |
| `shareHostNetworkNamespace` _boolean_ | If enabled, and ambient is enabled, the CNI agent will always share the network namespace of the host node it is running on. |  |  |
| `enableAmbientDetectionRetry` _boolean_ | If enabled, the CNI plugin will retry checking whether a pod is ambient enabled when there are errors. |  |  |


#### CNIAmbientEnablementSelector



CNIAmbientEnablementSelector defines the pod and namespace selectors used to identify ambient-enabled pods.



_Appears in:_
- [CNIAmbientConfig](#cniambientconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `podSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#labelselector-v1-meta)_ |  |  |  |
| `namespaceSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#labelselector-v1-meta)_ |  |  |  |


#### CNIConfig



Configuration for CNI.



_Appears in:_
- [CNIValues](#cnivalues)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hub` _string_ | Hub to pull the container image from. Image will be `Hub/Image:Tag-Variant`. |  |  |
| `tag` _string_ | The container image tag to pull. Image will be `Hub/Image:Tag-Variant`. |  |  |
| `variant` _string_ | The container image variant to pull. Options are "debug" or "distroless". Unset will use the default for the given version. |  |  |
| `image` _string_ | Image name to pull from. Image will be `Hub/Image:Tag-Variant`. If Image contains a "/", it will replace the entire `image` in the pod. |  |  |
| `pullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#pullpolicy-v1-core)_ | Specifies the image pull policy. one of Always, Never, IfNotPresent. Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. Cannot be updated.  More info: https://kubernetes.io/docs/concepts/containers/images#updating-images |  | Enum: [Always Never IfNotPresent]   |
| `cniBinDir` _string_ | The directory path within the cluster node's filesystem where the CNI binaries are to be installed. Typically /var/lib/cni/bin. |  |  |
| `cniConfDir` _string_ | The directory path within the cluster node's filesystem where the CNI configuration files are to be installed. Typically /etc/cni/net.d. |  |  |
| `cniConfFileName` _string_ | The name of the CNI plugin configuration file. Defaults to istio-cni.conf. |  |  |
| `cniNetnsDir` _string_ | The directory path within the cluster node's filesystem where network namespaces are located. Defaults to '/var/run/netns', in minikube/docker/others can be '/var/run/docker/netns'. |  |  |
| `excludeNamespaces` _string array_ | List of namespaces that should be ignored by the CNI plugin. |  |  |
| `affinity` _[Affinity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#affinity-v1-core)_ | K8s affinity to set on the istio-cni Pods. Can be used to exclude istio-cni from being scheduled on specified nodes. |  |  |
| `env` _object (keys:string, values:string)_ | Environment variables passed to the CNI container.  Examples: env:   ENV_VAR_1: value1   ENV_VAR_2: value2 |  |  |
| `daemonSetLabels` _object (keys:string, values:string)_ | Additional labels to apply to the istio-cni DaemonSet. |  |  |
| `daemonSetAnnotations` _object (keys:string, values:string)_ | Additional annotations to apply to the istio-cni DaemonSet. |  |  |
| `podAnnotations` _object (keys:string, values:string)_ | Additional annotations to apply to the istio-cni Pods.  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `podLabels` _object (keys:string, values:string)_ | Additional labels to apply to the istio-cni Pods. |  |  |
| `psp_cluster_role` _string_ | PodSecurityPolicy cluster role. No longer used anywhere. |  |  |
| `logging` _[GlobalLoggingConfig](#globalloggingconfig)_ | Same as `global.logging.level`, but will override it if set |  |  |
| `repair` _[CNIRepairConfig](#cnirepairconfig)_ | Configuration for the CNI Repair controller. |  |  |
| `chained` _boolean_ | Configure the plugin as a chained CNI plugin. When true, the configuration is added to the CNI chain; when false, the configuration is added as a standalone file in the CNI configuration directory. |  |  |
| `resource_quotas` _[ResourceQuotas](#resourcequotas)_ | The resource quotas configuration for the CNI DaemonSet. |  |  |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#resourcerequirements-v1-core)_ | The k8s resource requests and limits for the istio-cni Pods. |  |  |
| `privileged` _boolean_ | No longer used for CNI. See: https://github.com/istio/istio/issues/49004  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `seccompProfile` _[SeccompProfile](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#seccompprofile-v1-core)_ | The Container seccompProfile  See: https://kubernetes.io/docs/tutorials/security/seccomp/ |  |  |
| `ambient` _[CNIAmbientConfig](#cniambientconfig)_ | Configuration for Istio Ambient. |  |  |
| `provider` _string_ | Specifies the CNI provider. Can be either "default" or "multus". When set to "multus", an additional NetworkAttachmentDefinition resource is deployed to the cluster to allow the istio-cni plugin to be invoked in a cluster using the Multus CNI plugin. |  |  |
| `rollingMaxUnavailable` _[IntOrString](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#intorstring-intstr-util)_ | The number of pods that can be unavailable during a rolling update of the CNI DaemonSet (see `updateStrategy.rollingUpdate.maxUnavailable` here: https://kubernetes.io/docs/reference/kubernetes-api/workload-resources/daemon-set-v1/#DaemonSetSpec). May be specified as a number of pods or as a percent of the total number of pods at the start of the update. |  | XIntOrString: \{\}   |
| `istioOwnedCNIConfig` _boolean_ | Specifies if an Istio owned CNI config should be created. |  |  |
| `istioOwnedCNIConfigFileName` _string_ |  |  |  |
| `useAppArmorAnnotation` _boolean_ | Specifies whether to use the AppArmor annotation or the appArmorProfile field in the securityContext to configure the profile. See https://kubernetes.io/docs/tutorials/security/apparmor/ https://kubernetes.io/docs/reference/labels-annotations-taints/#container-apparmor-security-beta-kubernetes-io |  |  |
| `terminationGracePeriodSeconds` _integer_ | The duration in seconds the istio-cni pod needs to terminate gracefully. Defaults to the Kubernetes default of 30 seconds. See: https://kubernetes.io/docs/concepts/containers/container-lifecycle-hooks/#hook-handler-execution |  |  |
| `updateStrategy` _[DaemonSetUpdateStrategy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#daemonsetupdatestrategy-v1-apps)_ | The update strategy for the CNI DaemonSet. See https://kubernetes.io/docs/tasks/manage-daemon/update-daemon-set/ |  |  |
| `seLinuxOptions` _[SELinuxOptions](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#selinuxoptions-v1-core)_ | SELinux options for the CNI pod security context. |  |  |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#toleration-v1-core) array_ | K8s tolerations settings for CNI pods.  See https://kubernetes.io/docs/concepts/configuration/taint-and-toleration/ |  |  |


#### CNIGlobalConfig







_Appears in:_
- [CNIValues](#cnivalues)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `defaultResources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#resourcerequirements-v1-core)_ | See https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/#resource-requests-and-limits-of-pod-and-container  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `hub` _string_ | Specifies the docker hub for Istio images. |  |  |
| `imagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#pullpolicy-v1-core)_ | Specifies the image pull policy for the Istio images. one of Always, Never, IfNotPresent. Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. Cannot be updated.  More info: https://kubernetes.io/docs/concepts/containers/images#updating-images |  | Enum: [Always Never IfNotPresent]   |
| `imagePullSecrets` _string array_ | ImagePullSecrets for the control plane ServiceAccount, list of secrets in the same namespace to use for pulling any images in pods that reference this ServiceAccount. Must be set for any cluster configured with private docker registry. |  |  |
| `logAsJson` _boolean_ | Specifies whether istio components should output logs in json format by adding --log_as_json argument to each container. |  |  |
| `logging` _[GlobalLoggingConfig](#globalloggingconfig)_ | Specifies the global logging level settings for the Istio control plane components. |  |  |
| `tag` _string_ | Specifies the tag for the Istio docker images. |  |  |
| `variant` _string_ | The variant of the Istio container images to use. Options are "debug" or "distroless". Unset will use the default for the given version. |  |  |
| `platform` _string_ | Platform in which Istio is deployed. Possible values are: "openshift" and "gcp" An empty value means it is a vanilla Kubernetes distribution, therefore no special treatment will be considered. |  |  |
| `nativeNftables` _boolean_ | Specifies whether native nftables rules should be used instead of iptables rules for traffic redirection. |  |  |
| `networkPolicy` _[NetworkPolicyConfig](#networkpolicyconfig)_ | Settings related to Kubernetes NetworkPolicy. |  |  |


#### CNIRepairConfig







_Appears in:_
- [CNIConfig](#cniconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Controls whether repair behavior is enabled. |  |  |
| `hub` _string_ | Hub to pull the container image from. Image will be `Hub/Image:Tag-Variant`. |  |  |
| `tag` _string_ | The container image tag to pull. Image will be `Hub/Image:Tag-Variant`. |  |  |
| `image` _string_ | Image name to pull from. Image will be `Hub/Image:Tag-Variant`. If Image contains a "/", it will replace the entire `image` in the pod. |  |  |
| `labelPods` _boolean_ | The Repair controller has 3 modes (labelPods, deletePods, and repairPods). Pick which one meets your use cases. Note only one may be used. The mode defines the action the controller will take when a pod is detected as broken. If labelPods is true, the controller will label all broken pods with <brokenPodLabelKey>=<brokenPodLabelValue>. This is only capable of identifying broken pods; the user is responsible for fixing them (generally, by deleting them). Note this gives the DaemonSet a relatively high privilege, as modifying pod metadata/status can have wider impacts. |  |  |
| `repairPods` _boolean_ | The Repair controller has 3 modes (labelPods, deletePods, and repairPods). Pick which one meets your use cases. Note only one may be used. The mode defines the action the controller will take when a pod is detected as broken. If repairPods is true, the controller will dynamically repair any broken pod by setting up the pod networking configuration even after it has started. Note the pod will be crashlooping, so this may take a few minutes to become fully functional based on when the retry occurs. This requires no RBAC privilege, but will require the CNI agent to run as a privileged pod. |  |  |
| `createEvents` _string_ | No longer used.  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `deletePods` _boolean_ | The Repair controller has 3 modes (labelPods, deletePods, and repairPods). Pick which one meets your use cases. Note only one may be used. The mode defines the action the controller will take when a pod is detected as broken. If deletePods is true, the controller will delete the broken pod. The pod will then be rescheduled, hopefully onto a node that is fully ready. Note this gives the DaemonSet a relatively high privilege, as it can delete any Pod. |  |  |
| `brokenPodLabelKey` _string_ | The label key to apply to a broken pod when the controller is in labelPods mode. |  |  |
| `brokenPodLabelValue` _string_ | The label value to apply to a broken pod when the controller is in labelPods mode. |  |  |
| `initContainerName` _string_ | The name of the init container to use for the repairPods mode. |  |  |


#### CNIUsageConfig







_Appears in:_
- [PilotConfig](#pilotconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Controls whether CNI should be used. |  |  |
| `provider` _string_ | Specifies the CNI provider. Can be either "default" or "multus". When set to "multus", an annotation `k8s.v1.cni.cncf.io/networks` is set on injected pods to point to a NetworkAttachmentDefinition |  |  |


#### CNIValues







_Appears in:_
- [IstioCNISpec](#istiocnispec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cni` _[CNIConfig](#cniconfig)_ | Configuration for the Istio CNI plugin. |  |  |
| `global` _[CNIGlobalConfig](#cniglobalconfig)_ | Part of the global configuration applicable to the Istio CNI component. |  |  |




#### ClientTLSSettings

_Underlying type:_ _[struct{Mode ClientTLSSettingsTLSmode "json:\"mode,omitempty\""; ClientCertificate *string "json:\"clientCertificate,omitempty\""; PrivateKey *string "json:\"privateKey,omitempty\""; CaCertificates *string "json:\"caCertificates,omitempty\""; CredentialName *string "json:\"credentialName,omitempty\""; CaCertCredentialName *string "json:\"caCertCredentialName,omitempty\""; SubjectAltNames []string "json:\"subjectAltNames,omitempty\""; Sni *string "json:\"sni,omitempty\""; InsecureSkipVerify *bool "json:\"insecureSkipVerify,omitempty\""; CaCrl *string "json:\"caCrl,omitempty\""}](#struct{mode-clienttlssettingstlsmode-"json:\"mode,omitempty\"";-clientcertificate-*string-"json:\"clientcertificate,omitempty\"";-privatekey-*string-"json:\"privatekey,omitempty\"";-cacertificates-*string-"json:\"cacertificates,omitempty\"";-credentialname-*string-"json:\"credentialname,omitempty\"";-cacertcredentialname-*string-"json:\"cacertcredentialname,omitempty\"";-subjectaltnames-[]string-"json:\"subjectaltnames,omitempty\"";-sni-*string-"json:\"sni,omitempty\"";-insecureskipverify-*bool-"json:\"insecureskipverify,omitempty\"";-cacrl-*string-"json:\"cacrl,omitempty\""})_

SSL/TLS related settings for upstream connections. See Envoy's [TLS
context](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/transport_sockets/tls/v3/common.proto.html#common-tls-configuration)
for more details. These settings are common to both HTTP and TCP upstreams.


For example, the following rule configures a client to use mutual TLS
for connections to upstream database cluster.


```yaml
apiVersion: networking.istio.io/v1
kind: DestinationRule
metadata:
  name: db-mtls
spec:
  host: mydbserver.prod.svc.cluster.local
  trafficPolicy:
    tls:
      mode: MUTUAL
      clientCertificate: /etc/certs/myclientcert.pem
      privateKey: /etc/certs/client_private_key.pem
      caCertificates: /etc/certs/rootcacerts.pem
```


The following rule configures a client to use TLS when talking to a
foreign service whose domain matches *.foo.com.


```yaml
apiVersion: networking.istio.io/v1
kind: DestinationRule
metadata:
  name: tls-foo
spec:
  host: "*.foo.com"
  trafficPolicy:
    tls:
      mode: SIMPLE
```


The following rule configures a client to use Istio mutual TLS when talking
to rating services.


```yaml
apiVersion: networking.istio.io/v1
kind: DestinationRule
metadata:
  name: ratings-istio-mtls
spec:
  host: ratings.prod.svc.cluster.local
  trafficPolicy:
    tls:
      mode: ISTIO_MUTUAL
```



_Appears in:_
- [ConfigSource](#configsource)
- [MeshConfigCA](#meshconfigca)
- [MeshConfigOutboundTrafficPolicy](#meshconfigoutboundtrafficpolicy)
- [RemoteService](#remoteservice)
- [Tracing](#tracing)





#### ConditionReason

_Underlying type:_ _string_

ConditionReason represents a reason for a condition's current status.



_Appears in:_
- [StatusCondition](#statuscondition)



#### ConditionType

_Underlying type:_ _string_

ConditionType represents the type of a status condition (e.g., "Reconciled", "Ready").



_Appears in:_
- [StatusCondition](#statuscondition)



#### ConfigSource



ConfigSource describes information about a configuration store inside a
mesh. A single control plane instance can interact with one or more data
sources.



_Appears in:_
- [MeshConfig](#meshconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `address` _string_ | Address of the server implementing the Istio Mesh Configuration protocol (MCP). Can be IP address or a fully qualified DNS name. Use xds:// to specify a grpc-based xds backend, k8s:// to specify a k8s controller or fs:/// to specify a file-based backend with absolute path to the directory. |  |  |
| `tlsSettings` _[ClientTLSSettings](#clienttlssettings)_ | Use the tlsSettings to specify the tls mode to use. If the MCP server uses Istio mutual TLS and shares the root CA with istiod, specify the TLS mode as `ISTIO_MUTUAL`. |  |  |
| `subscribedResources` _[Resource](#resource) array_ | Describes the source of configuration, if nothing is specified default is MCP |  | Enum: [SERVICE_REGISTRY]   |


#### ConnectionPoolSettings



Connection pool settings for an upstream host. The settings apply to
each individual host in the upstream service.  See Envoy's [circuit
breaker](https://www.envoyproxy.io/docs/envoy/latest/intro/arch_overview/upstream/circuit_breaking)
for more details. Connection pool settings can be applied at the TCP
level as well as at HTTP level.


For example, the following rule sets a limit of 100 connections to redis
service called myredissrv with a connect timeout of 30ms


```yaml
apiVersion: networking.istio.io/v1
kind: DestinationRule
metadata:
  name: bookinfo-redis
spec:
  host: myredissrv.prod.svc.cluster.local
  trafficPolicy:
    connectionPool:
      tcp:
        maxConnections: 100
        connectTimeout: 30ms
        tcpKeepalive:
          time: 7200s
          interval: 75s
```



_Appears in:_
- [MeshConfigDefaultTrafficPolicy](#meshconfigdefaulttrafficpolicy)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `tcp` _[ConnectionPoolSettingsTCPSettings](#connectionpoolsettingstcpsettings)_ | Settings common to both HTTP and TCP upstream connections. |  |  |
| `http` _[ConnectionPoolSettingsHTTPSettings](#connectionpoolsettingshttpsettings)_ | HTTP connection pool settings. |  |  |


#### ConnectionPoolSettingsHTTPSettings

_Underlying type:_ _[struct{Http1MaxPendingRequests *int32 "json:\"http1MaxPendingRequests,omitempty\""; Http2MaxRequests *int32 "json:\"http2MaxRequests,omitempty\""; MaxRequestsPerConnection *int32 "json:\"maxRequestsPerConnection,omitempty\""; MaxRetries *int32 "json:\"maxRetries,omitempty\""; IdleTimeout *k8s.io/apimachinery/pkg/apis/meta/v1.Duration "json:\"idleTimeout,omitempty\""; H2UpgradePolicy ConnectionPoolSettingsHTTPSettingsH2UpgradePolicy "json:\"h2UpgradePolicy,omitempty\""; UseClientProtocol *bool "json:\"useClientProtocol,omitempty\""; MaxConcurrentStreams *int32 "json:\"maxConcurrentStreams,omitempty\""; Http2KeepAlive *ConnectionPoolSettingsHTTPSettingsConnectionKeepalive "json:\"http2KeepAlive,omitempty\""}](#struct{http1maxpendingrequests-*int32-"json:\"http1maxpendingrequests,omitempty\"";-http2maxrequests-*int32-"json:\"http2maxrequests,omitempty\"";-maxrequestsperconnection-*int32-"json:\"maxrequestsperconnection,omitempty\"";-maxretries-*int32-"json:\"maxretries,omitempty\"";-idletimeout-*k8sioapimachinerypkgapismetav1duration-"json:\"idletimeout,omitempty\"";-h2upgradepolicy-connectionpoolsettingshttpsettingsh2upgradepolicy-"json:\"h2upgradepolicy,omitempty\"";-useclientprotocol-*bool-"json:\"useclientprotocol,omitempty\"";-maxconcurrentstreams-*int32-"json:\"maxconcurrentstreams,omitempty\"";-http2keepalive-*connectionpoolsettingshttpsettingsconnectionkeepalive-"json:\"http2keepalive,omitempty\""})_

Settings applicable to HTTP1.1/HTTP2/GRPC connections.



_Appears in:_
- [ConnectionPoolSettings](#connectionpoolsettings)







#### ConnectionPoolSettingsTCPSettings

_Underlying type:_ _[struct{MaxConnections *int32 "json:\"maxConnections,omitempty\""; ConnectTimeout *k8s.io/apimachinery/pkg/apis/meta/v1.Duration "json:\"connectTimeout,omitempty\""; TcpKeepalive *ConnectionPoolSettingsTCPSettingsTcpKeepalive "json:\"tcpKeepalive,omitempty\""; MaxConnectionDuration *k8s.io/apimachinery/pkg/apis/meta/v1.Duration "json:\"maxConnectionDuration,omitempty\""; IdleTimeout *k8s.io/apimachinery/pkg/apis/meta/v1.Duration "json:\"idleTimeout,omitempty\""}](#struct{maxconnections-*int32-"json:\"maxconnections,omitempty\"";-connecttimeout-*k8sioapimachinerypkgapismetav1duration-"json:\"connecttimeout,omitempty\"";-tcpkeepalive-*connectionpoolsettingstcpsettingstcpkeepalive-"json:\"tcpkeepalive,omitempty\"";-maxconnectionduration-*k8sioapimachinerypkgapismetav1duration-"json:\"maxconnectionduration,omitempty\"";-idletimeout-*k8sioapimachinerypkgapismetav1duration-"json:\"idletimeout,omitempty\""})_

Settings common to both HTTP and TCP upstream connections.



_Appears in:_
- [ConnectionPoolSettings](#connectionpoolsettings)



#### ConnectionPoolSettingsTCPSettingsTcpKeepalive



TCP keepalive.



_Appears in:_
- [MeshConfig](#meshconfig)
- [RemoteService](#remoteservice)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `probes` _integer_ | Maximum number of keepalive probes to send without response before deciding the connection is dead. Default is to use the OS level configuration (unless overridden, Linux defaults to 9.) |  |  |
| `time` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | The time duration a connection needs to be idle before keep-alive probes start being sent. Default is to use the OS level configuration (unless overridden, Linux defaults to 7200s (ie 2 hours.) |  |  |
| `interval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | The time duration between keep-alive probes. Default is to use the OS level configuration (unless overridden, Linux defaults to 75s.) |  |  |


#### DefaultPodDisruptionBudgetConfig



DefaultPodDisruptionBudgetConfig specifies the default pod disruption budget configuration.


See https://kubernetes.io/docs/concepts/workloads/pods/disruptions/



_Appears in:_
- [GlobalConfig](#globalconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Controls whether a PodDisruptionBudget with a default minAvailable value of 1 is created for each deployment. |  |  |




#### ForwardClientCertDetails

_Underlying type:_ _string_

ForwardClientCertDetails controls how the x-forwarded-client-cert (XFCC)
header is handled by a proxy.
See [Envoy XFCC](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/filters/network/http_connection_manager/v3/http_connection_manager.proto.html#enum-extensions-filters-network-http-connection-manager-v3-httpconnectionmanager-forwardclientcertdetails)
header handling for more details.

_Validation:_
- Enum: [UNDEFINED SANITIZE FORWARD_ONLY APPEND_FORWARD SANITIZE_SET ALWAYS_FORWARD_ONLY]

_Appears in:_
- [ProxyConfigProxyHeaders](#proxyconfigproxyheaders)
- [Topology](#topology)

| Field | Description |
| --- | --- |
| `UNDEFINED` | Field is not set  |
| `SANITIZE` | Do not send the XFCC header to the next hop.  |
| `FORWARD_ONLY` | When the client connection is mTLS (Mutual TLS), forward the XFCC header in the request.  |
| `APPEND_FORWARD` | When the client connection is mTLS, append the client certificate information to the request’s XFCC header and forward it. This is the default value for sidecar proxies.  |
| `SANITIZE_SET` | When the client connection is mTLS, reset the XFCC header with the client certificate information and send it to the next hop. This is the default value for gateway proxies.  |
| `ALWAYS_FORWARD_ONLY` | Always forward the XFCC header in the request, regardless of whether the client connection is mTLS.  |


#### GlobalConfig



Global Configuration for Istio components.



_Appears in:_
- [Values](#values)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `arch` _[ArchConfig](#archconfig)_ | Specifies pod scheduling arch(amd64, ppc64le, s390x, arm64) and weight as follows:   0 - Never scheduled   1 - Least preferred   2 - No preference   3 - Most preferred  Deprecated: replaced by the affinity k8s settings which allows architecture nodeAffinity configuration of this behavior.  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `certSigners` _string array_ | List of certSigners to allow "approve" action in the ClusterRole |  |  |
| `configValidation` _boolean_ | Controls whether the server-side validation is enabled. |  |  |
| `defaultNodeSelector` _object (keys:string, values:string)_ | Default k8s node selector for all the Istio control plane components  See https://kubernetes.io/docs/concepts/configuration/assign-pod-node/#nodeselector  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `defaultPodDisruptionBudget` _[DefaultPodDisruptionBudgetConfig](#defaultpoddisruptionbudgetconfig)_ | Specifies the default pod disruption budget configuration. |  |  |
| `defaultResources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#resourcerequirements-v1-core)_ | Default k8s resources settings for all Istio control plane components.  See https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/#resource-requests-and-limits-of-pod-and-container  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `defaultTolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#toleration-v1-core) array_ | Default node tolerations to be applied to all deployments so that all pods can be scheduled to nodes with matching taints. Each component can overwrite these default values by adding its tolerations block in the relevant section below and setting the desired values. Configure this field in case that all pods of Istio control plane are expected to be scheduled to particular nodes with specified taints.  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `hub` _string_ | Specifies the docker hub for Istio images. |  |  |
| `imagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#pullpolicy-v1-core)_ | Specifies the image pull policy for the Istio images. one of Always, Never, IfNotPresent. Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. Cannot be updated.  More info: https://kubernetes.io/docs/concepts/containers/images#updating-images |  | Enum: [Always Never IfNotPresent]   |
| `imagePullSecrets` _string array_ | ImagePullSecrets for the control plane ServiceAccount, list of secrets in the same namespace to use for pulling any images in pods that reference this ServiceAccount. Must be set for any cluster configured with private docker registry. |  |  |
| `istioNamespace` _string_ | Specifies the default namespace for the Istio control plane components. |  |  |
| `logAsJson` _boolean_ | Specifies whether istio components should output logs in json format by adding --log_as_json argument to each container. |  |  |
| `logging` _[GlobalLoggingConfig](#globalloggingconfig)_ | Specifies the global logging level settings for the Istio control plane components. |  |  |
| `meshID` _string_ | The Mesh Identifier. It should be unique within the scope where meshes will interact with each other, but it is not required to be globally/universally unique. For example, if any of the following are true, then two meshes must have different Mesh IDs: - Meshes will have their telemetry aggregated in one place - Meshes will be federated together - Policy will be written referencing one mesh from the other  If an administrator expects that any of these conditions may become true in the future, they should ensure their meshes have different Mesh IDs assigned.  Within a multicluster mesh, each cluster must be (manually or auto) configured to have the same Mesh ID value. If an existing cluster 'joins' a multicluster mesh, it will need to be migrated to the new mesh ID. Details of migration TBD, and it may be a disruptive operation to change the Mesh ID post-install.  If the mesh admin does not specify a value, Istio will use the value of the mesh's Trust Domain. The best practice is to select a proper Trust Domain value. |  |  |
| `meshNetworks` _object (keys:string, values:[Network](#network))_ | Configure the mesh networks to be used by the Split Horizon EDS.  The following example defines two networks with different endpoints association methods. For `network1` all endpoints that their IP belongs to the provided CIDR range will be mapped to network1. The gateway for this network example is specified by its public IP address and port. The second network, `network2`, in this example is defined differently with all endpoints retrieved through the specified Multi-Cluster registry being mapped to network2. The gateway is also defined differently with the name of the gateway service on the remote cluster. The public IP for the gateway will be determined from that remote service (only LoadBalancer gateway service type is currently supported, for a NodePort type gateway service, it still need to be configured manually).  meshNetworks:   network1:     endpoints:     - fromCidr: "192.168.0.1/24"     gateways:     - address: 1.1.1.1       port: 80   network2:     endpoints:     - fromRegistry: reg1     gateways:     - registryServiceName: istio-ingressgateway.istio-system.svc.cluster.local       port: 443 |  |  |
| `multiCluster` _[MultiClusterConfig](#multiclusterconfig)_ | Specifies the Configuration for Istio mesh across multiple clusters through Istio gateways. |  |  |
| `network` _string_ | Network defines the network this cluster belong to. This name corresponds to the networks in the map of mesh networks. |  |  |
| `podDNSSearchNamespaces` _string array_ | Custom DNS config for the pod to resolve names of services in other clusters. Use this to add additional search domains, and other settings. see https://kubernetes.io/docs/concepts/services-networking/dns-pod-service/#dns-config This does not apply to gateway pods as they typically need a different set of DNS settings than the normal application pods (e.g. in multicluster scenarios). |  |  |
| `omitSidecarInjectorConfigMap` _boolean_ | Controls whether the creation of the sidecar injector ConfigMap should be skipped. Defaults to false. When set to true, the sidecar injector ConfigMap will not be created. |  |  |
| `operatorManageWebhooks` _boolean_ | Controls whether the WebhookConfiguration resource(s) should be created. The current behavior of Istiod is to manage its own webhook configurations. When this option is set to true, Istio Operator, instead of webhooks, manages the webhook configurations. When this option is set as false, webhooks manage their own webhook configurations. |  |  |
| `priorityClassName` _string_ | Specifies the k8s priorityClassName for the istio control plane components.  See https://kubernetes.io/docs/concepts/configuration/pod-priority-preemption/#priorityclass  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `proxy` _[ProxyConfig](#proxyconfig)_ | Specifies how proxies are configured within Istio. |  |  |
| `proxy_init` _[ProxyInitConfig](#proxyinitconfig)_ | Specifies the Configuration for proxy_init container which sets the pods' networking to intercept the inbound/outbound traffic. |  |  |
| `sds` _[SDSConfig](#sdsconfig)_ | Specifies the Configuration for the SecretDiscoveryService instead of using K8S secrets to mount the certificates. |  |  |
| `tag` _string_ | Specifies the tag for the Istio docker images. |  |  |
| `variant` _string_ | The variant of the Istio container images to use. Options are "debug" or "distroless". Unset will use the default for the given version. |  |  |
| `tracer` _[TracerConfig](#tracerconfig)_ | Specifies the Configuration for each of the supported tracers. |  |  |
| `remotePilotAddress` _string_ | Specifies the Istio control plane’s pilot Pod IP address or remote cluster DNS resolvable hostname. |  |  |
| `istiod` _[IstiodConfig](#istiodconfig)_ | Specifies the configution of istiod |  |  |
| `pilotCertProvider` _string_ | Configure the Pilot certificate provider. Currently, four providers are supported: "kubernetes", "istiod", "custom" and "none". |  |  |
| `jwtPolicy` _string_ | Configure the policy for validating JWT. This is deprecated and has no effect.  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `sts` _[STSConfig](#stsconfig)_ | Specifies the configuration for Security Token Service. |  |  |
| `revision` _string_ | Configures the revision this control plane is a part of |  |  |
| `mountMtlsCerts` _boolean_ | Controls whether the in-cluster MTLS key and certs are loaded from the secret volume mounts. |  |  |
| `caAddress` _string_ | The address of the CA for CSR. |  |  |
| `externalIstiod` _boolean_ | Controls whether one external istiod is enabled. |  |  |
| `configCluster` _boolean_ | Controls whether a remote cluster is the config cluster for an external istiod |  |  |
| `caName` _string_ | The name of the CA for workloads. For example, when caName=GkeWorkloadCertificate, GKE workload certificates will be used as the certificates for workloads. The default value is "" and when caName="", the CA will be configured by other mechanisms (e.g., environmental variable CA_PROVIDER). |  |  |
| `platform` _string_ | Platform in which Istio is deployed. Possible values are: "openshift" and "gcp" An empty value means it is a vanilla Kubernetes distribution, therefore no special treatment will be considered. |  |  |
| `ipFamilies` _string array_ | Defines which IP family to use for single stack or the order of IP families for dual-stack. Valid list items are "IPv4", "IPv6". More info: https://kubernetes.io/docs/concepts/services-networking/dual-stack/#services |  |  |
| `ipFamilyPolicy` _string_ | Controls whether Services are configured to use IPv4, IPv6, or both. Valid options are PreferDualStack, RequireDualStack, and SingleStack. More info: https://kubernetes.io/docs/concepts/services-networking/dual-stack/#services |  |  |
| `waypoint` _[WaypointConfig](#waypointconfig)_ | Specifies how waypoints are configured within Istio. |  |  |
| `trustBundleName` _string_ | Select a custom name for istiod's CA Root Cert ConfigMap. |  |  |
| `nativeNftables` _boolean_ | Specifies whether native nftables rules should be used instead of iptables rules for traffic redirection. |  |  |
| `networkPolicy` _[NetworkPolicyConfig](#networkpolicyconfig)_ | Settings related to Kubernetes NetworkPolicy. |  |  |
| `resourceScope` _[ResourceScope](#resourcescope)_ | Specifies resource scope for discovery selectors. This is useful when installing Istio on a cluster where some resources need to be owned by a cluster administrator and some can be owned by the mesh administrator. |  | Enum: [undefined all cluster namespace]   |
| `agentgateway` _[Agentgateway](#agentgateway)_ | Specifies how proxies are configured within Istio. |  |  |
| `enableReaderRBAC` _boolean_ | If true, install istio-reader service account and associated cluster role/binding, which are used for multicluster remote-secret workflows. |  |  |
| `readerServiceAccount` _[ReaderServiceAccount](#readerserviceaccount)_ | Optionally specify a custom service account to bind to the istio-reader ClusterRole. When set, the default istio-reader-service-account is not created. |  |  |
| `enableValuesConfigMap` _boolean_ | If true (the default), render the `values` ConfigMap containing the final Helm values used to render the chart. The ConfigMap is for debugging and external tooling only; disabling it has no effect on istiod. |  |  |


#### GlobalLoggingConfig



GlobalLoggingConfig specifies the global logging level settings for the Istio control plane components.



_Appears in:_
- [CNIConfig](#cniconfig)
- [CNIGlobalConfig](#cniglobalconfig)
- [GlobalConfig](#globalconfig)
- [ZTunnelGlobalConfig](#ztunnelglobalconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `level` _string_ | Comma-separated minimum per-scope logging level of messages to output, in the form of <scope>:<level>,<scope>:<level> The control plane has different scopes depending on component, but can configure default log level across all components If empty, default scope and level will be used as configured in code |  |  |


#### HTTPRetry



Describes the retry policy to use when a HTTP request fails. For
example, the following rule sets the maximum number of retries to 3 when
calling ratings:v1 service, with a 2s timeout per retry attempt.
A retry will be attempted if there is a connect-failure, refused_stream
or when the upstream server responds with Service Unavailable(503).


```yaml
apiVersion: networking.istio.io/v1
kind: VirtualService
metadata:
  name: ratings-route
spec:
  hosts:
  - ratings.prod.svc.cluster.local
  http:
  - route:
    - destination:
        host: ratings.prod.svc.cluster.local
        subset: v1
    retries:
      attempts: 3
      perTryTimeout: 2s
      retryOn: gateway-error,connect-failure,refused-stream
```



_Appears in:_
- [MeshConfig](#meshconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `attempts` _integer_ | Number of retries to be allowed for a given request. The interval between retries will be determined automatically (25ms+). When request `timeout` of the [HTTP route](https://istio.io/docs/reference/config/networking/virtual-service/#HTTPRoute) or `per_try_timeout` is configured, the actual number of retries attempted also depends on the specified request `timeout` and `per_try_timeout` values. MUST be >= 0. If `0`, retries will be disabled. The maximum possible number of requests made will be 1 + `attempts`. |  |  |
| `perTryTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | Timeout per attempt for a given request, including the initial call and any retries. Format: 1h/1m/1s/1ms. MUST be >=1ms. Default is same value as request `timeout` of the [HTTP route](https://istio.io/docs/reference/config/networking/virtual-service/#HTTPRoute), which means no timeout. |  |  |
| `retryOn` _string_ | Specifies the conditions under which retry takes place. One or more policies can be specified using a ‘,’ delimited list. See the [retry policies](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_filters/router_filter#x-envoy-retry-on) and [gRPC retry policies](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_filters/router_filter#x-envoy-retry-grpc-on) for more details.  In addition to the policies specified above, a list of HTTP status codes can be passed, such as `retryOn: "503,reset"`. Note these status codes refer to the actual responses received from the destination. For example, if a connection is reset, Istio will translate this to 503 for it's response. However, the destination did not return a 503 error, so this would not match `"503"` (it would, however, match `"reset"`).  If not specified, this defaults to `connect-failure,refused-stream,unavailable,cancelled`. |  |  |
| `retryRemoteLocalities` _boolean_ | Flag to specify whether the retries should retry to other localities. See the [retry plugin configuration](https://www.envoyproxy.io/docs/envoy/latest/intro/arch_overview/http/http_connection_management#retry-plugin-configuration) for more details. |  |  |
| `retryIgnorePreviousHosts` _boolean_ | Flag to specify whether the retries should ignore previously tried hosts during retry. Defaults to true. |  |  |
| `backoff` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | Specifies the minimum duration between retry attempts. If unset, default minimum duration of 25ms is used as base interval for exponetial backoff. This has an impact on the total number of retries that will be attempted based on the `attempts` field and route timeout. For example, with attempts is set to 3, backoff to 2s and timeout to 3s, the request will be retried only once. |  |  |




#### Istio (v1)



Istio represents an Istio Service Mesh deployment consisting of one or more
control plane instances (represented by one or more IstioRevision objects).
To deploy an Istio Service Mesh, a user creates an Istio object with the
desired Istio version and configuration. The operator then creates
an IstioRevision object, which in turn creates the underlying Deployment
objects for istiod and other control plane components, similar to how a
Deployment object in Kubernetes creates ReplicaSets that create the Pods.



_Appears in:_
- [IstioList](#istiolist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `sailoperator.io/v1` | | |
| `kind` _string_ | `Istio` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[IstioSpec](#istiospec)_ |  | \{ namespace:istio-system updateStrategy:map[type:InPlace] version:v1.32.2 \} |  |
| `status` _[IstioStatus](#istiostatus)_ |  |  |  |


#### IstioCNI (v1)



IstioCNI represents a deployment of the Istio CNI component.



_Appears in:_
- [IstioCNIList](#istiocnilist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `sailoperator.io/v1` | | |
| `kind` _string_ | `IstioCNI` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[IstioCNISpec](#istiocnispec)_ |  | \{ namespace:istio-cni version:v1.32.2 \} |  |
| `status` _[IstioCNIStatus](#istiocnistatus)_ |  |  |  |






#### IstioCNIList (v1)



IstioCNIList contains a list of IstioCNI





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `sailoperator.io/v1` | | |
| `kind` _string_ | `IstioCNIList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[IstioCNI](#istiocni) array_ |  |  |  |


#### IstioCNISpec



IstioCNISpec defines the desired state of IstioCNI



_Appears in:_
- [IstioCNI](#istiocni)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Defines the version of Istio to install. Must be one of: v1.32-latest, v1.32.2, v1.32.0, v1.31-latest, v1.31.6, v1.31.5, v1.31.4, v1.31.3, v1.31.2, v1.31.1, v1.31.0, master, v1.33.0-alpha.ffc75eb0. | v1.32.2 | Enum: [v1.32-latest v1.32.2 v1.32.0 v1.31-latest v1.31.6 v1.31.5 v1.31.4 v1.31.3 v1.31.2 v1.31.1 v1.31.0 v1.30-latest v1.30.10 v1.30.9 v1.30.8 v1.30.7 v1.30.6 v1.30.5 v1.30.4 v1.30.3 v1.30.2 v1.30.1 v1.30.0 v1.29-latest v1.29.10 v1.29.9 v1.29.8 v1.29.7 v1.29.6 v1.29.5 v1.29.4 v1.29.3 v1.29.2 v1.29.1 v1.29.0 v1.28-latest v1.28.10 v1.28.9 v1.28.8 v1.28.7 v1.28.6 v1.28.5 v1.28.4 v1.28.3 v1.28.2 v1.28.1 v1.28.0 v1.27-latest v1.27.9 v1.27.8 v1.27.7 v1.27.6 v1.27.5 v1.27.4 v1.27.3 v1.27.2 v1.27.1 v1.27.0 v1.26-latest v1.26.8 v1.26.7 v1.26.6 v1.26.5 v1.26.4 v1.26.3 v1.26.2 v1.26.1 v1.26.0 v1.25-latest v1.25.5 v1.25.4 v1.25.3 v1.25.2 v1.25.1 v1.24-latest v1.24.6 v1.24.5 v1.24.4 v1.24.3 v1.24.2 v1.24.1 v1.24.0 v1.23-latest v1.23.6 v1.23.5 v1.23.4 v1.23.3 v1.23.2 v1.22-latest v1.22.8 v1.22.7 v1.22.6 v1.22.5 v1.21.6 master v1.33.0-alpha.ffc75eb0]   |
| `profile` _string_ | The built-in installation configuration profile to use. The 'default' profile is always applied. On OpenShift, the 'openshift' profile is also applied on top of 'default'. Must be one of: ambient, default, demo, empty, openshift, openshift-ambient, preview, remote, stable. |  | Enum: [ambient default demo empty external openshift openshift-ambient preview remote stable]   |
| `namespace` _string_ | Namespace to which the Istio CNI component should be installed. Note that this field is immutable. | istio-cni |  |
| `values` _[CNIValues](#cnivalues)_ | Defines the values to be passed to the Helm charts when installing Istio CNI. |  |  |


#### IstioCNIStatus



IstioCNIStatus defines the observed state of IstioCNI



_Appears in:_
- [IstioCNI](#istiocni)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the most recent generation observed for this IstioCNI object. It corresponds to the object's generation, which is updated on mutation by the API Server. The information in the status pertains to this particular generation of the object. |  |  |
| `conditions` _[StatusCondition](#statuscondition) array_ | Represents the latest available observations of the object's current state. |  |  |
| `state` _[IstioCNIConditionReason](#istiocniconditionreason)_ | Reports the current state of the object. |  |  |






#### IstioList (v1)



IstioList contains a list of Istio





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `sailoperator.io/v1` | | |
| `kind` _string_ | `IstioList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[Istio](#istio) array_ |  |  |  |


#### IstioRevision (v1)



IstioRevision represents a single revision of an Istio Service Mesh deployment.
Users shouldn't create IstioRevision objects directly. Instead, they should
create an Istio object and allow the operator to create the underlying
IstioRevision object(s).



_Appears in:_
- [IstioRevisionList](#istiorevisionlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `sailoperator.io/v1` | | |
| `kind` _string_ | `IstioRevision` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[IstioRevisionSpec](#istiorevisionspec)_ |  |  |  |
| `status` _[IstioRevisionStatus](#istiorevisionstatus)_ |  |  |  |






#### IstioRevisionList (v1)



IstioRevisionList contains a list of IstioRevision





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `sailoperator.io/v1` | | |
| `kind` _string_ | `IstioRevisionList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[IstioRevision](#istiorevision) array_ |  |  |  |


#### IstioRevisionSpec



IstioRevisionSpec defines the desired state of IstioRevision



_Appears in:_
- [IstioRevision](#istiorevision)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Defines the version of Istio to install. Must be one of: v1.32.2, v1.32.0, v1.31.6, v1.31.5, v1.31.4, v1.31.3, v1.31.2, v1.31.1, v1.31.0, v1.33.0-alpha.ffc75eb0. |  | Enum: [v1.32.2 v1.32.0 v1.31.6 v1.31.5 v1.31.4 v1.31.3 v1.31.2 v1.31.1 v1.31.0 v1.30.10 v1.30.9 v1.30.8 v1.30.7 v1.30.6 v1.30.5 v1.30.4 v1.30.3 v1.30.2 v1.30.1 v1.30.0 v1.29.10 v1.29.9 v1.29.8 v1.29.7 v1.29.6 v1.29.5 v1.29.4 v1.29.3 v1.29.2 v1.29.1 v1.29.0 v1.28.10 v1.28.9 v1.28.8 v1.28.7 v1.28.6 v1.28.5 v1.28.4 v1.28.3 v1.28.2 v1.28.1 v1.28.0 v1.27.9 v1.27.8 v1.27.7 v1.27.6 v1.27.5 v1.27.4 v1.27.3 v1.27.2 v1.27.1 v1.27.0 v1.26.8 v1.26.7 v1.26.6 v1.26.5 v1.26.4 v1.26.3 v1.26.2 v1.26.1 v1.26.0 v1.25.5 v1.25.4 v1.25.3 v1.25.2 v1.25.1 v1.24.6 v1.24.5 v1.24.4 v1.24.3 v1.24.2 v1.24.1 v1.24.0 v1.23.6 v1.23.5 v1.23.4 v1.23.3 v1.23.2 v1.22.8 v1.22.7 v1.22.6 v1.22.5 v1.21.6 v1.33.0-alpha.ffc75eb0]   |
| `namespace` _string_ | Namespace to which the Istio components should be installed. |  |  |
| `values` _[Values](#values)_ | Defines the values to be passed to the Helm charts when installing Istio. |  |  |


#### IstioRevisionStatus



IstioRevisionStatus defines the observed state of IstioRevision



_Appears in:_
- [IstioRevision](#istiorevision)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the most recent generation observed for this IstioRevision object. It corresponds to the object's generation, which is updated on mutation by the API Server. The information in the status pertains to this particular generation of the object. |  |  |
| `conditions` _[StatusCondition](#statuscondition) array_ | Represents the latest available observations of the object's current state. |  |  |
| `state` _[IstioRevisionConditionReason](#istiorevisionconditionreason)_ | Reports the current state of the object. |  |  |


#### IstioRevisionTag (v1)



IstioRevisionTag references an Istio or IstioRevision object and serves as an alias for sidecar injection. It can be used to manage stable revision tags without having to use istioctl or helm directly. See https://istio.io/latest/docs/setup/upgrade/canary/#stable-revision-labels for more information on the concept.



_Appears in:_
- [IstioRevisionTagList](#istiorevisiontaglist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `sailoperator.io/v1` | | |
| `kind` _string_ | `IstioRevisionTag` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[IstioRevisionTagSpec](#istiorevisiontagspec)_ |  |  |  |
| `status` _[IstioRevisionTagStatus](#istiorevisiontagstatus)_ |  |  |  |






#### IstioRevisionTagList (v1)



IstioRevisionTagList contains a list of IstioRevisionTags





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `sailoperator.io/v1` | | |
| `kind` _string_ | `IstioRevisionTagList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[IstioRevisionTag](#istiorevisiontag) array_ |  |  |  |


#### IstioRevisionTagSpec



IstioRevisionTagSpec defines the desired state of IstioRevisionTag



_Appears in:_
- [IstioRevisionTag](#istiorevisiontag)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `targetRef` _[TargetReference](#targetreference)_ |  |  | Required: \{\}   |


#### IstioRevisionTagStatus



IstioRevisionStatus defines the observed state of IstioRevision



_Appears in:_
- [IstioRevisionTag](#istiorevisiontag)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the most recent generation observed for this IstioRevisionTag object. It corresponds to the object's generation, which is updated on mutation by the API Server. The information in the status pertains to this particular generation of the object. |  |  |
| `conditions` _[StatusCondition](#statuscondition) array_ | Represents the latest available observations of the object's current state. |  |  |
| `state` _[IstioRevisionTagConditionReason](#istiorevisiontagconditionreason)_ | Reports the current state of the object. |  |  |
| `istiodNamespace` _string_ | IstiodNamespace stores the namespace of the corresponding Istiod instance |  |  |
| `istioRevision` _string_ | IstioRevision stores the name of the referenced IstioRevision |  |  |


#### IstioSpec



IstioSpec defines the desired state of Istio



_Appears in:_
- [Istio](#istio)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Defines the version of Istio to install. Must be one of: v1.32-latest, v1.32.2, v1.32.0, v1.31-latest, v1.31.6, v1.31.5, v1.31.4, v1.31.3, v1.31.2, v1.31.1, v1.31.0, master, v1.33.0-alpha.ffc75eb0. | v1.32.2 | Enum: [v1.32-latest v1.32.2 v1.32.0 v1.31-latest v1.31.6 v1.31.5 v1.31.4 v1.31.3 v1.31.2 v1.31.1 v1.31.0 v1.30-latest v1.30.10 v1.30.9 v1.30.8 v1.30.7 v1.30.6 v1.30.5 v1.30.4 v1.30.3 v1.30.2 v1.30.1 v1.30.0 v1.29-latest v1.29.10 v1.29.9 v1.29.8 v1.29.7 v1.29.6 v1.29.5 v1.29.4 v1.29.3 v1.29.2 v1.29.1 v1.29.0 v1.28-latest v1.28.10 v1.28.9 v1.28.8 v1.28.7 v1.28.6 v1.28.5 v1.28.4 v1.28.3 v1.28.2 v1.28.1 v1.28.0 v1.27-latest v1.27.9 v1.27.8 v1.27.7 v1.27.6 v1.27.5 v1.27.4 v1.27.3 v1.27.2 v1.27.1 v1.27.0 v1.26-latest v1.26.8 v1.26.7 v1.26.6 v1.26.5 v1.26.4 v1.26.3 v1.26.2 v1.26.1 v1.26.0 v1.25-latest v1.25.5 v1.25.4 v1.25.3 v1.25.2 v1.25.1 v1.24-latest v1.24.6 v1.24.5 v1.24.4 v1.24.3 v1.24.2 v1.24.1 v1.24.0 v1.23-latest v1.23.6 v1.23.5 v1.23.4 v1.23.3 v1.23.2 v1.22-latest v1.22.8 v1.22.7 v1.22.6 v1.22.5 v1.21.6 master v1.33.0-alpha.ffc75eb0]   |
| `updateStrategy` _[IstioUpdateStrategy](#istioupdatestrategy)_ | Defines the update strategy to use when the version in the Istio CR is updated. | \{ type:InPlace \} |  |
| `profile` _string_ | The built-in installation configuration profile to use. The 'default' profile is always applied. On OpenShift, the 'openshift' profile is also applied on top of 'default'. Must be one of: ambient, default, demo, empty, openshift, openshift-ambient, preview, remote, stable. |  | Enum: [ambient default demo empty external openshift openshift-ambient preview remote stable]   |
| `namespace` _string_ | Namespace to which the Istio components should be installed. Note that this field is immutable. | istio-system |  |
| `values` _[Values](#values)_ | Defines the values to be passed to the Helm charts when installing Istio. |  |  |


#### IstioStatus



IstioStatus defines the observed state of Istio



_Appears in:_
- [Istio](#istio)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the most recent generation observed for this Istio object. It corresponds to the object's generation, which is updated on mutation by the API Server. The information in the status pertains to this particular generation of the object. |  |  |
| `conditions` _[StatusCondition](#statuscondition) array_ | Represents the latest available observations of the object's current state. |  |  |
| `state` _[IstioConditionReason](#istioconditionreason)_ | Reports the current state of the object. |  |  |
| `activeRevisionName` _string_ | The name of the active revision. |  |  |
| `revisions` _[RevisionSummary](#revisionsummary)_ | Reports information about the underlying IstioRevisions. |  |  |


#### IstioUpdateStrategy



IstioUpdateStrategy defines how the control plane should be updated when the version in
the Istio CR is updated.



_Appears in:_
- [IstioSpec](#istiospec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[UpdateStrategyType](#updatestrategytype)_ | Type of strategy to use. Can be "InPlace" or "RevisionBased". When the "InPlace" strategy is used, the existing Istio control plane is updated in-place. The workloads therefore don't need to be moved from one control plane instance to another. When the "RevisionBased" strategy is used, a new Istio control plane instance is created for every change to the Istio.spec.version field. The old control plane remains in place until all workloads have been moved to the new control plane instance.  The "InPlace" strategy is the default.  TODO: change default to "RevisionBased" | InPlace | Enum: [InPlace RevisionBased]   |
| `inactiveRevisionDeletionGracePeriodSeconds` _integer_ | Defines how many seconds the operator should wait before removing a non-active revision after all the workloads have stopped using it. You may want to set this value on the order of minutes. The minimum is 0 and the default value is 30. |  | Minimum: 0   |
| `updateWorkloads` _boolean_ | Deprecated: This field has never been implemented and will be removed in a future release. Use IstioRevisionTag with targetRef pointing to the Istio resource for automatic workload migration. |  |  |


#### IstiodConfig







_Appears in:_
- [GlobalConfig](#globalconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enableAnalysis` _boolean_ | If enabled, istiod will perform config analysis |  |  |


#### IstiodRemoteConfig







_Appears in:_
- [PilotConfig](#pilotconfig)
- [Values](#values)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `injectionURL` _string_ | URL to use for sidecar injector webhook. |  |  |
| `injectionPath` _string_ | Path to use for the sidecar injector webhook service. |  |  |
| `injectionCABundle` _string_ | injector ca bundle |  |  |
| `enabled` _boolean_ | Indicates if this cluster/install should consume a "remote" istiod instance, |  |  |
| `enabledLocalInjectorIstiod` _boolean_ | If `true`, indicates that this cluster/install should consume a "local istiod" installation, local istiod inject sidecars |  |  |


#### LocalityLoadBalancerSetting



Locality-weighted load balancing allows administrators to control the
distribution of traffic to endpoints based on the localities of where the
traffic originates and where it will terminate. These localities are
specified using arbitrary labels that designate a hierarchy of localities in
{region}/{zone}/{sub-zone} form. For additional detail refer to
[Locality Weight](https://www.envoyproxy.io/docs/envoy/latest/intro/arch_overview/upstream/load_balancing/locality_weight)
The following example shows how to setup locality weights mesh-wide.


Given a mesh with workloads and their service deployed to "us-west/zone1/\*"
and "us-west/zone2/\*". This example specifies that when traffic accessing a
service originates from workloads in "us-west/zone1/\*", 80% of the traffic
will be sent to endpoints in "us-west/zone1/\*", i.e the same zone, and the
remaining 20% will go to endpoints in "us-west/zone2/\*". This setup is
intended to favor routing traffic to endpoints in the same locality.
A similar setting is specified for traffic originating in "us-west/zone2/\*".


```yaml
  distribute:
    - from: us-west/zone1/*
      to:
        "us-west/zone1/*": 80
        "us-west/zone2/*": 20
    - from: us-west/zone2/*
      to:
        "us-west/zone1/*": 20
        "us-west/zone2/*": 80
```


If the goal of the operator is not to distribute load across zones and
regions but rather to restrict the regionality of failover to meet other
operational requirements an operator can set a 'failover' policy instead of
a 'distribute' policy.


The following example sets up a locality failover policy for regions.
Assume a service resides in zones within us-east, us-west & eu-west
this example specifies that when endpoints within us-east become unhealthy
traffic should failover to endpoints in any zone or sub-zone within eu-west
and similarly us-west should failover to us-east.


```yaml
  failover:
    - from: us-east
      to: eu-west
    - from: us-west
      to: us-east
```



_Appears in:_
- [MeshConfig](#meshconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `distribute` _[LocalityLoadBalancerSettingDistribute](#localityloadbalancersettingdistribute) array_ | Optional: only one of distribute, failover or failoverPriority can be set. Explicitly specify loadbalancing weight across different zones and geographical locations. Refer to [Locality weighted load balancing](https://www.envoyproxy.io/docs/envoy/latest/intro/arch_overview/upstream/load_balancing/locality_weight) If empty, the locality weight is set according to the endpoints number within it. |  |  |
| `failover` _[LocalityLoadBalancerSettingFailover](#localityloadbalancersettingfailover) array_ | Optional: only one of distribute, failover or failoverPriority can be set. Explicitly specify the region traffic will land on when endpoints in local region becomes unhealthy. Should be used together with OutlierDetection to detect unhealthy endpoints. Note: if no OutlierDetection specified, this will not take effect. |  |  |
| `failoverPriority` _string array_ | failoverPriority is an ordered list of labels used to sort endpoints to do priority based load balancing. This is to support traffic failover across different groups of endpoints. Two kinds of labels can be specified: - Specify only label keys `[key1, key2, key3]`, istio would compare the label values of client with endpoints.   Suppose there are total N label keys `[key1, key2, key3, ...keyN]` specified:    1. Endpoints matching all N labels with the client proxy have priority P(0) i.e. the highest priority.   2. Endpoints matching the first N-1 labels with the client proxy have priority P(1) i.e. second highest priority.   3. By extension of this logic, endpoints matching only the first label with the client proxy has priority P(N-1) i.e. second lowest priority.   4. All the other endpoints have priority P(N) i.e. lowest priority.  - Specify labels with key and value `[key1=value1, key2=value2, key3=value3]`, istio would compare the labels with endpoints.   Suppose there are total N labels `[key1=value1, key2=value2, key3=value3, ...keyN=valueN]` specified:    1. Endpoints matching all N labels have priority P(0) i.e. the highest priority.   2. Endpoints matching the first N-1 labels have priority P(1) i.e. second highest priority.   3. By extension of this logic, endpoints matching only the first label has priority P(N-1) i.e. second lowest priority.   4. All the other endpoints have priority P(N) i.e. lowest priority.  Note: For a label to be considered for match, the previous labels must match, i.e. nth label would be considered matched only if first n-1 labels match.  It can be any label specified on both client and server workloads. The following labels which have special semantic meaning are also supported:    - `topology.istio.io/network` is used to match the network metadata of an endpoint, which can be specified by pod/namespace label `topology.istio.io/network`, sidecar env `ISTIO_META_NETWORK` or MeshNetworks.   - `topology.istio.io/cluster` is used to match the clusterID of an endpoint, which can be specified by pod label `topology.istio.io/cluster` or pod env `ISTIO_META_CLUSTER_ID`.   - `topology.kubernetes.io/region` is used to match the region metadata of an endpoint, which maps to Kubernetes node label `topology.kubernetes.io/region` or the deprecated label `failure-domain.beta.kubernetes.io/region`.   - `topology.kubernetes.io/zone` is used to match the zone metadata of an endpoint, which maps to Kubernetes node label `topology.kubernetes.io/zone` or the deprecated label `failure-domain.beta.kubernetes.io/zone`.   - `topology.istio.io/subzone` is used to match the subzone metadata of an endpoint, which maps to Istio node label `topology.istio.io/subzone`.   - `kubernetes.io/hostname` is used to match the current node of an endpoint, which maps to Kubernetes node label `kubernetes.io/hostname`.  The below topology config indicates the following priority levels:  ```yaml failoverPriority: - "topology.istio.io/network" - "topology.kubernetes.io/region" - "topology.kubernetes.io/zone" - "topology.istio.io/subzone" ```  1. endpoints match same [network, region, zone, subzone] label with the client proxy have the highest priority. 2. endpoints have same [network, region, zone] label but different [subzone] label with the client proxy have the second highest priority. 3. endpoints have same [network, region] label but different [zone] label with the client proxy have the third highest priority. 4. endpoints have same [network] but different [region] labels with the client proxy have the fourth highest priority. 5. all the other endpoints have the same lowest priority.  Suppose a service associated endpoints reside in multi clusters, the below example represents: 1. endpoints in `clusterA` and has `version=v1` label have P(0) priority. 2. endpoints not in `clusterA` but has `version=v1` label have P(1) priority. 2. all the other endpoints have P(2) priority.  ```yaml failoverPriority: - "version=v1" - "topology.istio.io/cluster=clusterA" ```  Optional: only one of distribute, failover or failoverPriority can be set. And it should be used together with `OutlierDetection` to detect unhealthy endpoints, otherwise has no effect. |  |  |
| `enabled` _boolean_ | Enable locality load balancing. This is DestinationRule-level and will override mesh-wide settings in entirety. e.g. true means that turn on locality load balancing for this DestinationRule no matter what mesh-wide settings is. |  |  |


#### LocalityLoadBalancerSettingDistribute



Describes how traffic originating in the 'from' zone or sub-zone is
distributed over a set of 'to' zones. Syntax for specifying a zone is
{region}/{zone}/{sub-zone} and terminal wildcards are allowed on any
segment of the specification. Examples:


`*` - matches all localities


`us-west/*` - all zones and sub-zones within the us-west region


`us-west/zone-1/*` - all sub-zones within us-west/zone-1



_Appears in:_
- [LocalityLoadBalancerSetting](#localityloadbalancersetting)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `from` _string_ | Originating locality, '/' separated, e.g. 'region/zone/sub_zone'. |  |  |
| `to` _object (keys:string, values:integer)_ | Map of upstream localities to traffic distribution weights. The sum of all weights should be 100. Any locality not present will receive no traffic. |  |  |


#### LocalityLoadBalancerSettingFailover



Specify the traffic failover policy across regions. Since zone and sub-zone
failover is supported by default this only needs to be specified for
regions when the operator needs to constrain traffic failover so that
the default behavior of failing over to any endpoint globally does not
apply. This is useful when failing over traffic across regions would not
improve service health or may need to be restricted for other reasons
like regulatory controls.



_Appears in:_
- [LocalityLoadBalancerSetting](#localityloadbalancersetting)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `from` _string_ | Originating region. |  |  |
| `to` _string_ | Destination region the traffic will fail over to when endpoints in the 'from' region becomes unhealthy. |  |  |


#### MeshConfig



MeshConfig defines mesh-wide settings for the Istio service mesh.



_Appears in:_
- [Values](#values)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `proxyListenPort` _integer_ | Port on which Envoy should listen for all outbound traffic to other services. Default port is 15001. |  |  |
| `proxyInboundListenPort` _integer_ | Port on which Envoy should listen for all inbound traffic to the pod/vm will be captured to. Default port is 15006. |  |  |
| `proxyHttpPort` _integer_ | Port on which Envoy should listen for HTTP PROXY requests if set. |  |  |
| `connectTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | Connection timeout used by Envoy. (MUST be >=1ms) Default timeout is 10s. |  |  |
| `hboneIdleTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | Idle timeout configured on Envoy proxies for their connection pools to ztunnel via HBONE. This controls how long Envoy will keep idle connections to ztunnel before closing them. Note: This setting is applied only on the Envoy proxy side; ztunnel does not use it. Default timeout is 1 hour (3600s). For environments with aggressive IP address reuse, it is recommended to set this to a value less than the CNI IP cooldown period to prevent stale connection reuse. For example, if your CNI has a 30s cooldown period, setting this to 15s is recommended. |  |  |
| `tcpKeepalive` _[ConnectionPoolSettingsTCPSettingsTcpKeepalive](#connectionpoolsettingstcpsettingstcpkeepalive)_ | If set then set `SO_KEEPALIVE` on the socket to enable TCP Keepalives. |  |  |
| `ingressClass` _string_ | Class of ingress resources to be processed by Istio ingress controller. This corresponds to the value of `kubernetes.io/ingress.class` annotation. |  |  |
| `ingressService` _string_ | Name of the Kubernetes service used for the istio ingress controller. If no ingress controller is specified, the default value `istio-ingressgateway` is used. |  |  |
| `ingressControllerMode` _[MeshConfigIngressControllerMode](#meshconfigingresscontrollermode)_ | Defines whether to use Istio ingress controller for annotated or all ingress resources. Default mode is `STRICT`. |  | Enum: [UNSPECIFIED OFF DEFAULT STRICT]   |
| `ingressSelector` _string_ | Defines which gateway deployment to use as the Ingress controller. This field corresponds to the Gateway.selector field, and will be set as `istio: INGRESS_SELECTOR`. By default, `ingressgateway` is used, which will select the default IngressGateway as it has the `istio: ingressgateway` labels. It is recommended that this is the same value as ingressService. |  |  |
| `enableTracing` _boolean_ | Flag to control generation of trace spans and request IDs. Requires a trace span collector defined in the proxy configuration. |  |  |
| `accessLogFile` _string_ | File address for the proxy access log (e.g. /dev/stdout). Empty value disables access logging. |  |  |
| `accessLogFormat` _string_ | Format for the proxy access log Empty value results in proxy's default access log format |  |  |
| `accessLogEncoding` _[MeshConfigAccessLogEncoding](#meshconfigaccesslogencoding)_ | Encoding for the proxy access log (`TEXT` or `JSON`). Default value is `TEXT`. |  | Enum: [TEXT JSON]   |
| `enableEnvoyAccessLogService` _boolean_ | This flag enables Envoy's gRPC Access Log Service. See [Access Log Service](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/access_loggers/grpc/v3/als.proto) for details about Envoy's gRPC Access Log Service API. Default value is `false`. |  |  |
| `disableEnvoyListenerLog` _boolean_ | This flag disables Envoy Listener logs. See [Listener Access Log](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/listener/v3/listener.proto#envoy-v3-api-field-config-listener-v3-listener-access-log) Istio Enables Envoy's listener access logs on "NoRoute" response flag. Default value is `false`. |  |  |
| `defaultConfig` _[MeshConfigProxyConfig](#meshconfigproxyconfig)_ | Default proxy config used by gateway and sidecars. In case of Kubernetes, the proxy config is applied once during the injection process, and remain constant for the duration of the pod. The rest of the mesh config can be changed at runtime and config gets distributed dynamically. On Kubernetes, this can be overridden on individual pods with the `proxy.istio.io/config` annotation. |  |  |
| `outboundTrafficPolicy` _[MeshConfigOutboundTrafficPolicy](#meshconfigoutboundtrafficpolicy)_ | Set the default behavior of the sidecar for handling outbound traffic from the application. This does not apply to gateways.  Can be overridden at a Sidecar level by setting the `OutboundTrafficPolicy` in the [Sidecar API](https://istio.io/docs/reference/config/networking/sidecar/#OutboundTrafficPolicy).  Default mode is `ALLOW_ANY`, which means outbound traffic to unknown destinations will be allowed. |  |  |
| `inboundTrafficPolicy` _[MeshConfigInboundTrafficPolicy](#meshconfiginboundtrafficpolicy)_ | Set the default behavior of the sidecar for handling inbound traffic to the application.  If your application listens on localhost, you will need to set this to `LOCALHOST`. |  |  |
| `configSources` _[ConfigSource](#configsource) array_ | ConfigSource describes a source of configuration data for networking rules, and other Istio configuration artifacts. Multiple data sources can be configured for a single control plane. |  |  |
| `enableAutoMtls` _boolean_ | This flag is used to enable mutual `TLS` automatically for service to service communication within the mesh, default true. If set to true, and a given service does not have a corresponding `DestinationRule` configured, or its `DestinationRule` does not have ClientTLSSettings specified, Istio configures client side TLS configuration appropriately. More specifically, If the upstream authentication policy is in `STRICT` mode, use Istio provisioned certificate for mutual `TLS` to connect to upstream. If upstream service is in plain text mode, use plain text. If the upstream authentication policy is in PERMISSIVE mode, Istio configures clients to use mutual `TLS` when server sides are capable of accepting mutual `TLS` traffic. If service `DestinationRule` exists and has `ClientTLSSettings` specified, that is always used instead. |  |  |
| `trustDomain` _string_ | The trust domain corresponds to the trust root of a system. Refer to [SPIFFE-ID](https://github.com/spiffe/spiffe/blob/master/standards/SPIFFE-ID.md#21-trust-domain) |  |  |
| `trustDomainAliases` _string array_ | The trust domain aliases represent the aliases of `trustDomain`. For example, if we have ```yaml trustDomain: td1 trustDomainAliases: ["td2", "td3"] ``` Any service with the identity `td1/ns/foo/sa/a-service-account`, `td2/ns/foo/sa/a-service-account`, or `td3/ns/foo/sa/a-service-account` will be treated the same in the Istio mesh. |  |  |
| `caCertificates` _[MeshConfigCertificateData](#meshconfigcertificatedata) array_ | The extra root certificates for workload-to-workload communication. The plugin certificates (the 'cacerts' secret) or self-signed certificates (the 'istio-ca-secret' secret) are automatically added by Istiod. The CA certificate that signs the workload certificates is automatically added by Istio Agent. |  |  |
| `defaultServiceExportTo` _string array_ | The default value for the ServiceEntry.exportTo field and services imported through container registry integrations, e.g. this applies to Kubernetes Service resources. The value is a list of namespace names and reserved namespace aliases. The allowed namespace aliases are: ``` * - All Namespaces . - Current Namespace ~ - No Namespace ``` If not set the system will use "*" as the default value which implies that services are exported to all namespaces.  `All namespaces` is a reasonable default for implementations that don't need to restrict access or visibility of services across namespace boundaries. If that requirement is present it is generally good practice to make the default `Current namespace` so that services are only visible within their own namespaces by default. Operators can then expand the visibility of services to other namespaces as needed. Use of `No Namespace` is expected to be rare but can have utility for deployments where dependency management needs to be precise even within the scope of a single namespace.  For further discussion see the reference documentation for `ServiceEntry`, `Sidecar`, and `Gateway`. |  |  |
| `defaultVirtualServiceExportTo` _string array_ | The default value for the VirtualService.exportTo field. Has the same syntax as `defaultServiceExportTo`.  If not set the system will use "*" as the default value which implies that virtual services are exported to all namespaces |  |  |
| `defaultDestinationRuleExportTo` _string array_ | The default value for the `DestinationRule.exportTo` field. Has the same syntax as `defaultServiceExportTo`.  If not set the system will use "*" as the default value which implies that destination rules are exported to all namespaces |  |  |
| `rootNamespace` _string_ | The namespace to treat as the administrative root namespace for Istio configuration. When processing a leaf namespace Istio will search for declarations in that namespace first and if none are found it will search in the root namespace. Any matching declaration found in the root namespace is processed as if it were declared in the leaf namespace.  The precise semantics of this processing are documented on each resource type. |  |  |
| `localityLbSetting` _[LocalityLoadBalancerSetting](#localityloadbalancersetting)_ | Locality based load balancing distribution or failover settings. If unspecified, locality based load balancing will be enabled by default. Only one of locality_lb_setting and zone_aware_lb_setting should be enabled; if both are set, zone_aware_lb_setting takes precedence and this setting is ignored. Failover settings, require outlierDetection to actually take effect for a particular service, see https://istio.io/latest/docs/tasks/traffic-management/locality-load-balancing/failover/ |  |  |
| `zoneAwareLbSetting` _[ZoneAwareLoadBalancerSetting](#zoneawareloadbalancersetting)_ | Zone Aware based load balancing settings. Only one of locality_lb_setting and zone_aware_lb_setting should be enabled, if unspecified zone_aware_lb_setting is disabled by default. If both are set, zone_aware_lb_setting takes precedence over locality_lb_setting. Additionally, Zone Aware LB is only supported in Sidecar mode and only takes effect on proxies configured with `ISTIO_META_ENABLE_SELF_DISCOVERY=true` (via `proxyMetadata`); see [ZoneAwareLoadBalancerSetting](https://istio.io/latest/docs/reference/config/networking/destination-rule/#ZoneAwareLoadBalancerSetting). |  |  |
| `dnsRefreshRate` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | Configures DNS refresh rate for Envoy clusters of type `STRICT_DNS` Default refresh rate is `60s`. |  |  |
| `h2UpgradePolicy` _[MeshConfigH2UpgradePolicy](#meshconfigh2upgradepolicy)_ | Specify if http1.1 connections should be upgraded to http2 by default. if sidecar is installed on all pods in the mesh, then this should be set to `UPGRADE`. If one or more services or namespaces do not have sidecar(s), then this should be set to `DO_NOT_UPGRADE`. It can be enabled by destination using the `destinationRule.trafficPolicy.connectionPool.http.h2UpgradePolicy` override. |  | Enum: [DO_NOT_UPGRADE UPGRADE]   |
| `inboundClusterStatName` _string_ | Name to be used while emitting statistics for inbound clusters. The same pattern is used while computing stat prefix for network filters like TCP and Redis. By default, Istio emits statistics with the pattern `inbound\|<port>\|<port-name>\|<service-FQDN>`. For example `inbound\|7443\|grpc-reviews\|reviews.prod.svc.cluster.local`. This can be used to override that pattern.  A Pattern can be composed of various pre-defined variables. The following variables are supported.  - `%SERVICE%` - Will be substituted with short hostname of the service. - `%SERVICE_NAME%` - Will be substituted with name of the service. - `%SERVICE_FQDN%` - Will be substituted with FQDN of the service. - `%SERVICE_PORT%` - Will be substituted with port of the service. - `%TARGET_PORT%`  - Will be substituted with the target port of the service. - `%SERVICE_PORT_NAME%` - Will be substituted with port name of the service.  Following are some examples of supported patterns for reviews:  - `%SERVICE_FQDN%_%SERVICE_PORT%` will use reviews.prod.svc.cluster.local_7443 as the stats name. - `%SERVICE%` will use reviews.prod as the stats name. |  |  |
| `outboundClusterStatName` _string_ | Name to be used while emitting statistics for outbound clusters. The same pattern is used while computing stat prefix for network filters like TCP and Redis. By default, Istio emits statistics with the pattern `outbound\|<port>\|<subsetname>\|<service-FQDN>`. For example `outbound\|8080\|v2\|reviews.prod.svc.cluster.local`. This can be used to override that pattern.  A Pattern can be composed of various pre-defined variables. The following variables are supported.  - `%SERVICE%` - Will be substituted with short hostname of the service. - `%SERVICE_NAME%` - Will be substituted with name of the service. - `%SERVICE_FQDN%` - Will be substituted with FQDN of the service. - `%SERVICE_PORT%` - Will be substituted with port of the service. - `%SERVICE_PORT_NAME%` - Will be substituted with port name of the service. - `%SUBSET_NAME%` - Will be substituted with subset.  Following are some examples of supported patterns for reviews:  - `%SERVICE_FQDN%_%SERVICE_PORT%` will use `reviews.prod.svc.cluster.local_7443` as the stats name. - `%SERVICE%` will use reviews.prod as the stats name. |  |  |
| `serviceScopeConfigs` _[MeshConfigServiceScopeConfigs](#meshconfigservicescopeconfigs) array_ | Scope to be applied to select services. |  |  |
| `enablePrometheusMerge` _boolean_ | If enabled, Istio agent will merge metrics exposed by the application with metrics from Envoy and Istio agent. The sidecar injection will replace `prometheus.io` annotations present on the pod and redirect them towards Istio agent, which will then merge metrics of from the application with Istio metrics. This relies on the annotations `prometheus.io/scrape`, `prometheus.io/port`, and `prometheus.io/path` annotations. If you are running a separately managed Envoy with an Istio sidecar, this may cause issues, as the metrics will collide. In this case, it is recommended to disable aggregation on that deployment with the `prometheus.istio.io/merge-metrics: "false"` annotation. If not specified, this will be enabled by default. |  |  |
| `extensionProviders` _[MeshConfigExtensionProvider](#meshconfigextensionprovider) array_ | Defines a list of extension providers that extend Istio's functionality. For example, the AuthorizationPolicy can be used with an extension provider to delegate the authorization decision to a custom authorization system. |  | MaxItems: 1000   |
| `defaultProviders` _[MeshConfigDefaultProviders](#meshconfigdefaultproviders)_ | Specifies extension providers to use by default in Istio configuration resources. |  |  |
| `discoverySelectors` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#labelselector-v1-meta) array_ | A list of Kubernetes selectors that specify the set of namespaces that Istio considers when computing configuration updates for sidecars. This can be used to reduce Istio's computational load by limiting the number of entities (including services, pods, and endpoints) that are watched and processed. If omitted, Istio will use the default behavior of processing all namespaces in the cluster. Elements in the list are disjunctive (OR semantics), i.e. a namespace will be included if it matches any selector. The following example selects any namespace that matches either below: 1. The namespace has both of these labels: `env: prod` and `region: us-east1` 2. The namespace has label `app` equal to `cassandra` or `spark`. ```yaml discoverySelectors:   - matchLabels:       env: prod       region: us-east1   - matchExpressions:     - key: app       operator: In       values:         - cassandra         - spark ``` Refer to the [Kubernetes selector docs](https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/#label-selectors) for additional detail on selector semantics. |  |  |
| `pathNormalization` _[MeshConfigProxyPathNormalization](#meshconfigproxypathnormalization)_ | ProxyPathNormalization configures how URL paths in incoming and outgoing HTTP requests are normalized by the sidecars and gateways. The normalized paths will be used in all aspects through the requests' lifetime on the sidecars and gateways, which includes routing decisions in outbound direction (client proxy), authorization policy match and enforcement in inbound direction (server proxy), and the URL path proxied to the upstream service. If not set, the NormalizationType.DEFAULT configuration will be used. |  |  |
| `defaultHttpRetryPolicy` _[HTTPRetry](#httpretry)_ | Configure the default HTTP retry policy. The default number of retry attempts is set at 2 for these errors:   "connect-failure,refused-stream,unavailable,cancelled,retriable-status-codes". Setting the number of attempts to 0 disables retry policy globally. This setting can be overridden on a per-host basis using the Virtual Service API. All settings in the retry policy except `perTryTimeout` can currently be configured globally via this field. |  |  |
| `defaultInboundHttpRetryPolicy` _[HTTPRetry](#httpretry)_ | Configure the default retry policy for inbound routes on sidecars.  By default, a sidecar retries requests that were reset before they reached the application, using Envoy's `reset-before-request` condition with 2 attempts. Because such a request never reached the application, retrying it is safe even for non-idempotent methods. This shields clients from races where the application closes an idle connection while a request is in flight.  Setting the number of attempts to 0 disables the inbound retry policy mesh-wide, for example `defaultInboundHttpRetryPolicy: \{\}`.  Only `attempts`, `retryOn` and `backoff` apply here. `perTryTimeout`, `retryRemoteLocalities` and `retryIgnorePreviousHosts` are ignored, since an inbound route always targets the single local application cluster.  The inbound retry policy is never applied to ports declared as gRPC, where `reset-before-request` does not work well for streaming services.  Note this is distinct from `defaultHttpRetryPolicy`, which applies to outbound traffic to other services. Configuring one does not affect the other. |  |  |
| `meshMTLS` _[MeshConfigTLSConfig](#meshconfigtlsconfig)_ | The below configuration parameters can be used to specify TLSConfig for mesh traffic. For example, a user could enable min TLS version for ISTIO_MUTUAL traffic and specify a curve for non ISTIO_MUTUAL traffic like below: ```yaml meshConfig:   meshMTLS:     minProtocolVersion: TLSV1_3   tlsDefaults:     Note: applicable only for non ISTIO_MUTUAL scenarios     ecdhCurves:       - P-256       - P-512 ``` Configuration of mTLS for traffic between workloads with ISTIO_MUTUAL TLS traffic.  Note: Mesh mTLS does not respect ECDH curves or signature algorithms. |  |  |
| `tlsDefaults` _[MeshConfigTLSConfig](#meshconfigtlsconfig)_ | Configuration of TLS for all traffic except for ISTIO_MUTUAL mode. For ISTIO_MUTUAL TLS settings, use meshMTLS configuration. |  |  |
| `defaultTrafficPolicy` _[MeshConfigDefaultTrafficPolicy](#meshconfigdefaulttrafficpolicy)_ | The default traffic policy applied to outbound clusters in the mesh, providing a baseline that DestinationRules inherit and override per block. Without this, a DestinationRule that sets `connectionPool` or `outlierDetection` has no mesh-level baseline, and unset blocks fall back to Istio's built-in defaults. |  |  |
| `serviceEntryVisibility` _[ServiceEntryVisibility](#serviceentryvisibility)_ | ServiceEntryVisibility lets a mesh administrator control the visibility of ServiceEntry resources mesh-wide, without relying on external admission validation. When unset, ServiceEntry behaves as it does today (public visibility, cluster-wide; ambient ignores `exportTo`). |  |  |
| `certSignerNamespaceMap` _object (keys:string, values:string)_ | Maps workload namespace to the Kubernetes CSR signer suffix authorized for that namespace when Istiod acts as a registration authority (EXTERNAL_CA=ISTIOD_RA_KUBERNETES_API). The full signer name passed to the Kubernetes API is CERT_SIGNER_DOMAIN + "/" + mapped_value. If the map is non-empty, a CreateCertificate request for a non-default signer (i.e. `ISTIO_META_CERT_SIGNER` is set) is rejected with `PermissionDenied` unless the namespace of every identity in the CSR is present in the map and mapped to the requested signer. Requests that do not set a signer use the default signer and are always allowed, so namespaces that are not present in the map are restricted to the default signer. A mapped namespace may still use the default signer: the map restricts which non-default signer a namespace may request, it does not lock a namespace to its mapped signer. The default signer remains available to all namespaces. Only the namespace of the SPIFFE identity is matched; the trust domain is ignored, so the same entry applies to that namespace in every trust domain. If the map is empty, no signer authorization is enforced (default, backward-compatible behavior). |  |  |


#### MeshConfigAccessLogEncoding

_Underlying type:_ _string_



_Validation:_
- Enum: [TEXT JSON]

_Appears in:_
- [MeshConfig](#meshconfig)

| Field | Description |
| --- | --- |
| `TEXT` | text encoding for the proxy access log  |
| `JSON` | json encoding for the proxy access log  |




#### MeshConfigCA







_Appears in:_
- [MeshConfig](#meshconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `address` _string_ | REQUIRED. Address of the CA server implementing the Istio CA gRPC API. Can be IP address or a fully qualified DNS name with port Eg: custom-ca.default.svc.cluster.local:8932, 192.168.23.2:9000 |  | Required: \{\}   |
| `tlsSettings` _[ClientTLSSettings](#clienttlssettings)_ | Use the tlsSettings to specify the tls mode to use. Regarding tlsSettings: - DISABLE MODE is legitimate for the case Istiod is making the request via an Envoy sidecar. DISABLE MODE can also be used for testing - TLS MUTUAL MODE be on by default. If the CA certificates (cert bundle to verify the CA server's certificate) is omitted, Istiod will use the system root certs to verify the CA server's certificate. |  |  |
| `requestTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | timeout for forward CSR requests from Istiod to External CA Default: 10s |  |  |
| `istiodSide` _boolean_ | Use istiodSide to specify CA Server integrate to Istiod side or Agent side Default: true |  |  |


#### MeshConfigCertificateData







_Appears in:_
- [MeshConfig](#meshconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `pem` _string_ | The PEM data of the certificate. |  |  |
| `spiffeBundleUrl` _string_ | The SPIFFE bundle endpoint URL that complies to: https://github.com/spiffe/spiffe/blob/master/standards/SPIFFE_Trust_Domain_and_Bundle.md#the-spiffe-trust-domain-and-bundle The endpoint should support authentication based on Web PKI: https://github.com/spiffe/spiffe/blob/master/standards/SPIFFE_Trust_Domain_and_Bundle.md#521-web-pki The certificate is retrieved from the endpoint. |  |  |
| `certSigners` _string array_ | when Istiod is acting as RA(registration authority) If set, they are used for these signers. Otherwise, this trustAnchor is used for all signers. |  |  |
| `trustDomains` _string array_ | Optional. Specify the list of trust domains to which this trustAnchor data belongs. If set, they are used for these trust domains. Otherwise, this trustAnchor is used for default trust domain and its aliases. Note that we can have multiple trustAnchor data for a same trustDomain. In that case, trustAnchors with a same trust domain will be merged and used together to verify peer certificates. If neither certSigners nor trustDomains is set, this trustAnchor is used for all trust domains and all signers. If only trustDomains is set, this trustAnchor is used for these trustDomains and all signers. If only certSigners is set, this trustAnchor is used for these certSigners and all trust domains. If both certSigners and trustDomains is set, this trustAnchor is only used for these signers and trust domains. |  |  |


#### MeshConfigDefaultProviders



Holds the name references to the providers that will be used by default
in other Istio configuration resources if the provider is not specified.


These names must match a provider defined in `extensionProviders` that is
one of the supported tracing providers.



_Appears in:_
- [MeshConfig](#meshconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `tracing` _string array_ | Name of the default provider(s) for tracing. |  |  |
| `metrics` _string array_ | Name of the default provider(s) for metrics. |  |  |
| `accessLogging` _string array_ | Name of the default provider(s) for access logging. |  |  |


#### MeshConfigDefaultTrafficPolicy



DefaultTrafficPolicy defines mesh-wide baseline traffic settings for outbound
clusters. Only connection pool and outlier detection are configurable here, the
two settings that benefit from a mesh-wide baseline. A DestinationRule overrides a
baseline block when it sets the corresponding policy, and inherits it otherwise.



_Appears in:_
- [MeshConfig](#meshconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `connectionPool` _[ConnectionPoolSettings](#connectionpoolsettings)_ | Baseline connection pool settings for outbound clusters. A DestinationRule that sets `connectionPool` overrides this whole block; otherwise this baseline applies. |  |  |
| `outlierDetection` _[OutlierDetection](#outlierdetection)_ | Baseline outlier detection for outbound clusters. A DestinationRule that sets `outlierDetection` overrides this whole block; otherwise this baseline applies. |  |  |


#### MeshConfigExtensionProvider







_Appears in:_
- [MeshConfig](#meshconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | REQUIRED. A unique name identifying the extension provider. |  | Required: \{\}   |
| `envoyExtAuthzHttp` _[MeshConfigExtensionProviderEnvoyExternalAuthorizationHttpProvider](#meshconfigextensionproviderenvoyexternalauthorizationhttpprovider)_ | Configures an external authorizer that implements the Envoy ext_authz filter authorization check service using the HTTP API. |  |  |
| `envoyExtAuthzGrpc` _[MeshConfigExtensionProviderEnvoyExternalAuthorizationGrpcProvider](#meshconfigextensionproviderenvoyexternalauthorizationgrpcprovider)_ | Configures an external authorizer that implements the Envoy ext_authz filter authorization check service using the gRPC API. |  |  |
| `zipkin` _[MeshConfigExtensionProviderZipkinTracingProvider](#meshconfigextensionproviderzipkintracingprovider)_ | Configures a tracing provider that uses the Zipkin API. |  |  |
| `datadog` _[MeshConfigExtensionProviderDatadogTracingProvider](#meshconfigextensionproviderdatadogtracingprovider)_ | Configures a Datadog tracing provider. |  |  |
| `skywalking` _[MeshConfigExtensionProviderSkyWalkingTracingProvider](#meshconfigextensionproviderskywalkingtracingprovider)_ | Configures a Apache SkyWalking provider. |  |  |
| `opentelemetry` _[MeshConfigExtensionProviderOpenTelemetryTracingProvider](#meshconfigextensionprovideropentelemetrytracingprovider)_ | Configures an OpenTelemetry tracing provider. |  |  |
| `prometheus` _[MeshConfigExtensionProviderPrometheusMetricsProvider](#meshconfigextensionproviderprometheusmetricsprovider)_ | Configures a Prometheus metrics provider. |  |  |
| `envoyFileAccessLog` _[MeshConfigExtensionProviderEnvoyFileAccessLogProvider](#meshconfigextensionproviderenvoyfileaccesslogprovider)_ | Configures an Envoy File Access Log provider. |  |  |
| `envoyHttpAls` _[MeshConfigExtensionProviderEnvoyHttpGrpcV3LogProvider](#meshconfigextensionproviderenvoyhttpgrpcv3logprovider)_ | Configures an Envoy Access Logging Service provider for HTTP traffic. |  |  |
| `envoyTcpAls` _[MeshConfigExtensionProviderEnvoyTcpGrpcV3LogProvider](#meshconfigextensionproviderenvoytcpgrpcv3logprovider)_ | Configures an Envoy Access Logging Service provider for TCP traffic. |  |  |
| `envoyOtelAls` _[MeshConfigExtensionProviderEnvoyOpenTelemetryLogProvider](#meshconfigextensionproviderenvoyopentelemetrylogprovider)_ | Configures an Envoy Open Telemetry Access Logging Service provider. |  |  |
| `sds` _[MeshConfigExtensionProviderSDSProvider](#meshconfigextensionprovidersdsprovider)_ | Configures an Extension Provider for SDS. This can be used to configure an external SDS service to supply secrets for certain Gateways for example. This is useful for scenarios where the secrets are stored in an external secret store like Vault. The secret should be configured with sds://provider-name format. |  |  |


#### MeshConfigExtensionProviderDatadogTracingProvider



Defines configuration for a Datadog tracer.



_Appears in:_
- [MeshConfigExtensionProvider](#meshconfigextensionprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `service` _string_ | REQUIRED. Specifies the service for the Datadog agent. The format is `[<Namespace>/]<Hostname>`. The specification of `<Namespace>` is required only when it is insufficient to unambiguously resolve a service in the service registry. The `<Hostname>` is a fully qualified host name of a service defined by the Kubernetes service or ServiceEntry.  Example: "datadog.default.svc.cluster.local" or "bar/datadog.example.com". |  | Required: \{\}   |
| `port` _integer_ | REQUIRED. Specifies the port of the service. |  | Required: \{\}   |
| `maxTagLength` _integer_ | Optional. Controls the overall path length allowed in a reported span. NOTE: currently only controls max length of the path tag. |  |  |


#### MeshConfigExtensionProviderEnvoyExternalAuthorizationGrpcProvider







_Appears in:_
- [MeshConfigExtensionProvider](#meshconfigextensionprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `service` _string_ | REQUIRED. Specifies the service that implements the Envoy ext_authz gRPC authorization service. The format is `[<Namespace>/]<Hostname>`. The specification of `<Namespace>` is required only when it is insufficient to unambiguously resolve a service in the service registry. The `<Hostname>` is a fully qualified host name of a service defined by the Kubernetes service or ServiceEntry.  Example: "my-ext-authz.foo.svc.cluster.local" or "bar/my-ext-authz.example.com". |  | Required: \{\}   |
| `port` _integer_ | REQUIRED. Specifies the port of the service. |  | Required: \{\}   |
| `timeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | The maximum duration that the proxy will wait for a response from the provider, this is the timeout for a specific request (default timeout: 600s). When this timeout condition is met, the proxy marks the communication to the authorization service as failure. In this situation, the response sent back to the client will depend on the configured `failOpen` field. |  |  |
| `failOpen` _boolean_ | If true, the HTTP request or TCP connection will be allowed even if the communication with the authorization service has failed, or if the authorization service has returned a HTTP 5xx error. Default is false. For HTTP request, it will be rejected with 403 (HTTP Forbidden). For TCP connection, it will be closed immediately. |  |  |
| `clearRouteCache` _boolean_ | If true, clears route cache in order to allow the external authorization service to correctly affect routing decisions. If true, recalculate routes with the new ExtAuthZ added/removed headers. Default is false |  |  |
| `statusOnError` _string_ | Sets the HTTP status that is returned to the client when there is a network error to the authorization service. The default status is "403" (HTTP Forbidden). |  |  |
| `includeRequestBodyInCheck` _[MeshConfigExtensionProviderEnvoyExternalAuthorizationRequestBody](#meshconfigextensionproviderenvoyexternalauthorizationrequestbody)_ | If set, the client request body will be included in the authorization request sent to the authorization service. |  |  |


#### MeshConfigExtensionProviderEnvoyExternalAuthorizationHttpProvider







_Appears in:_
- [MeshConfigExtensionProvider](#meshconfigextensionprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `service` _string_ | REQUIRED. Specifies the service that implements the Envoy ext_authz HTTP authorization service. The format is `[<Namespace>/]<Hostname>`. The specification of `<Namespace>` is required only when it is insufficient to unambiguously resolve a service in the service registry. The `<Hostname>` is a fully qualified host name of a service defined by the Kubernetes service or ServiceEntry.  Example: "my-ext-authz.foo.svc.cluster.local" or "bar/my-ext-authz.example.com". |  | Required: \{\}   |
| `port` _integer_ | REQUIRED. Specifies the port of the service. |  | Required: \{\}   |
| `timeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | The maximum duration that the proxy will wait for a response from the provider (default timeout: 600s). When this timeout condition is met, the proxy marks the communication to the authorization service as failure. In this situation, the response sent back to the client will depend on the configured `failOpen` field. |  |  |
| `pathPrefix` _string_ | Sets a prefix to the value of authorization request header *Path*. For example, setting this to "/check" for an original user request at path "/admin" will cause the authorization check request to be sent to the authorization service at the path "/check/admin" instead of "/admin". |  |  |
| `failOpen` _boolean_ | If true, the user request will be allowed even if the communication with the authorization service has failed, or if the authorization service has returned a HTTP 5xx error. Default is false and the request will be rejected with "Forbidden" response. |  |  |
| `clearRouteCache` _boolean_ | If true, clears route cache in order to allow the external authorization service to correctly affect routing decisions. If true, recalculate routes with the new ExtAuthZ added/removed headers. Default is false |  |  |
| `statusOnError` _string_ | Sets the HTTP status that is returned to the client when there is a network error to the authorization service. The default status is "403" (HTTP Forbidden). |  |  |
| `includeHeadersInCheck` _string array_ | DEPRECATED. Use includeRequestHeadersInCheck instead.  Deprecated: Marked as deprecated in mesh/v1alpha1/config.proto. |  |  |
| `includeRequestHeadersInCheck` _string array_ | List of client request headers that should be included in the authorization request sent to the authorization service. Note that in addition to the headers specified here following headers are included by default: 1. *Host*, *Method*, *Path* and *Content-Length* are automatically sent. 2. *Content-Length* will be set to 0 and the request will not have a message body. However, the authorization request can include the buffered client request body (controlled by includeRequestBodyInCheck setting), consequently the value of Content-Length of the authorization request reflects the size of its payload size.  Exact, prefix and suffix matches are supported (similar to the [authorization policy rule syntax](https://istio.io/latest/docs/reference/config/security/authorization-policy/#Rule) except the presence match): - Exact match: "abc" will match on value "abc". - Prefix match: "abc*" will match on value "abc" and "abcd". - Suffix match: "*abc" will match on value "abc" and "xabc". |  |  |
| `includeAdditionalHeadersInCheck` _object (keys:string, values:string)_ | Set of additional fixed headers that should be included in the authorization request sent to the authorization service. Key is the header name and value is the header value. Note that client request of the same key or headers specified in includeRequestHeadersInCheck will be overridden. |  |  |
| `includeRequestBodyInCheck` _[MeshConfigExtensionProviderEnvoyExternalAuthorizationRequestBody](#meshconfigextensionproviderenvoyexternalauthorizationrequestbody)_ | If set, the client request body will be included in the authorization request sent to the authorization service. |  |  |
| `headersToUpstreamOnAllow` _string array_ | List of headers from the authorization service that should be added or overridden in the original request and forwarded to the upstream when the authorization check result is allowed (HTTP code 200). If not specified, the original request will not be modified and forwarded to backend as-is. When the authorization service allows a request, each listed header returned in its response is added to the original request, replacing any existing header with the same name. If the authorization service omits a listed header, any client-supplied value for that header is forwarded to the backend unchanged. If the backend trusts such a header to carry an identity or a role, the authorization service must set it on every allowed response, or the deployment must strip it from client requests before the authorization check; otherwise a client can supply the header value directly.  Exact, prefix and suffix matches are supported (similar to the [authorization policy rule syntax](https://istio.io/latest/docs/reference/config/security/authorization-policy/#Rule) except the presence match): - Exact match: "abc" will match on value "abc". - Prefix match: "abc*" will match on value "abc" and "abcd". - Suffix match: "*abc" will match on value "abc" and "xabc". |  |  |
| `headersToDownstreamOnDeny` _string array_ | List of headers from the authorization service that should be forwarded to downstream when the authorization check result is not allowed (HTTP code other than 200). If not specified, all the authorization response headers, except *Authority (Host)* will be in the response to the downstream. When a header is included in this list, *Path*, *Status*, *Content-Length*, *WWWAuthenticate* and *Location* are automatically added. Note, the body from the authorization service is always included in the response to downstream.  Exact, prefix and suffix matches are supported (similar to the [authorization policy rule syntax](https://istio.io/latest/docs/reference/config/security/authorization-policy/#Rule) except the presence match): - Exact match: "abc" will match on value "abc". - Prefix match: "abc*" will match on value "abc" and "abcd". - Suffix match: "*abc" will match on value "abc" and "xabc". |  |  |
| `headersToDownstreamOnAllow` _string array_ | List of headers from the authorization service that should be forwarded to downstream when the authorization check result is allowed (HTTP code 200). If not specified, the original response will not be modified and forwarded to downstream as-is. Note, any existing headers will be overridden.  Exact, prefix and suffix matches are supported (similar to the [authorization policy rule syntax](https://istio.io/latest/docs/reference/config/security/authorization-policy/#Rule) except the presence match): - Exact match: "abc" will match on value "abc". - Prefix match: "abc*" will match on value "abc" and "abcd". - Suffix match: "*abc" will match on value "abc" and "xabc". |  |  |




#### MeshConfigExtensionProviderEnvoyFileAccessLogProvider



Defines configuration for Envoy-based access logging that writes to
local files (and/or standard streams).



_Appears in:_
- [MeshConfigExtensionProvider](#meshconfigextensionprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `path` _string_ | Path to a local file to write the access log entries. This may be used to write to streams, via `/dev/stderr` and `/dev/stdout` If unspecified, defaults to `/dev/stdout`. |  |  |
| `logFormat` _[MeshConfigExtensionProviderEnvoyFileAccessLogProviderLogFormat](#meshconfigextensionproviderenvoyfileaccesslogproviderlogformat)_ | Optional. Allows overriding of the default access log format. |  |  |
| `omitEmptyValues` _boolean_ | Optional. If set to true, when command operators are evaluated to null, For text format, the output of the empty operator is changed from "-" to an empty string. For json format, the keys with null values are omitted in the output structure. |  |  |




#### MeshConfigExtensionProviderEnvoyHttpGrpcV3LogProvider



Defines configuration for an Envoy [Access Logging Service](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/access_loggers/grpc/v3/als.proto#grpc-access-log-service-als)
integration for HTTP traffic.



_Appears in:_
- [MeshConfigExtensionProvider](#meshconfigextensionprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `service` _string_ | REQUIRED. Specifies the service that implements the Envoy ALS gRPC authorization service. The format is `[<Namespace>/]<Hostname>`. The specification of `<Namespace>` is required only when it is insufficient to unambiguously resolve a service in the service registry. The `<Hostname>` is a fully qualified host name of a service defined by the Kubernetes service or ServiceEntry.  Example: "envoy-als.foo.svc.cluster.local" or "bar/envoy-als.example.com". |  | Required: \{\}   |
| `port` _integer_ | REQUIRED. Specifies the port of the service. |  | Required: \{\}   |
| `logName` _string_ | Optional. The friendly name of the access log. Defaults: -  "http_envoy_accesslog" -  "listener_envoy_accesslog" |  |  |
| `filterStateObjectsToLog` _string array_ | Optional. Additional filter state objects to log. |  |  |
| `additionalRequestHeadersToLog` _string array_ | Optional. Additional request headers to log. |  |  |
| `additionalResponseHeadersToLog` _string array_ | Optional. Additional response headers to log. |  |  |
| `additionalResponseTrailersToLog` _string array_ | Optional. Additional response trailers to log. |  |  |


#### MeshConfigExtensionProviderEnvoyOpenTelemetryLogProvider



Defines configuration for an Envoy [OpenTelemetry (gRPC) Access Log](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/access_loggers/open_telemetry/v3/logs_service.proto)



_Appears in:_
- [MeshConfigExtensionProvider](#meshconfigextensionprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `service` _string_ | REQUIRED. Specifies the service that implements the Envoy ALS gRPC authorization service. The format is `[<Namespace>/]<Hostname>`. The specification of `<Namespace>` is required only when it is insufficient to unambiguously resolve a service in the service registry. The `<Hostname>` is a fully qualified host name of a service defined by the Kubernetes service or ServiceEntry.  Example: "envoy-als.foo.svc.cluster.local" or "bar/envoy-als.example.com". |  | Required: \{\}   |
| `port` _integer_ | REQUIRED. Specifies the port of the service. |  | Required: \{\}   |
| `logName` _string_ | Optional. The friendly name of the access log. Defaults: - "otel_envoy_accesslog" |  |  |
| `logFormat` _[MeshConfigExtensionProviderEnvoyOpenTelemetryLogProviderLogFormat](#meshconfigextensionproviderenvoyopentelemetrylogproviderlogformat)_ | Optional. Format for the proxy access log Empty value results in proxy's default access log format, following Envoy access logging formatting. |  |  |




#### MeshConfigExtensionProviderEnvoyTcpGrpcV3LogProvider



Defines configuration for an Envoy [Access Logging Service](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/access_loggers/grpc/v3/als.proto#grpc-access-log-service-als)
integration for TCP traffic.



_Appears in:_
- [MeshConfigExtensionProvider](#meshconfigextensionprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `service` _string_ | REQUIRED. Specifies the service that implements the Envoy ALS gRPC authorization service. The format is `[<Namespace>/]<Hostname>`. The specification of `<Namespace>` is required only when it is insufficient to unambiguously resolve a service in the service registry. The `<Hostname>` is a fully qualified host name of a service defined by the Kubernetes service or ServiceEntry.  Example: "envoy-als.foo.svc.cluster.local" or "bar/envoy-als.example.com". |  | Required: \{\}   |
| `port` _integer_ | REQUIRED. Specifies the port of the service. |  | Required: \{\}   |
| `logName` _string_ | Optional. The friendly name of the access log. Defaults: - "tcp_envoy_accesslog" - "listener_envoy_accesslog" |  |  |
| `filterStateObjectsToLog` _string array_ | Optional. Additional filter state objects to log. |  |  |








#### MeshConfigExtensionProviderLightstepTracingProvider



Defines configuration for a Lightstep tracer.
Note: Lightstep has moved to OpenTelemetry-based integrations. Istio 1.15+
will generate OpenTelemetry-compatible configuration when using this option.



_Appears in:_
- [MeshConfigExtensionProvider](#meshconfigextensionprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `service` _string_ | REQUIRED. Specifies the service for the Lightstep collector. The format is `[<Namespace>/]<Hostname>`. The specification of `<Namespace>` is required only when it is insufficient to unambiguously resolve a service in the service registry. The `<Hostname>` is a fully qualified host name of a service defined by the Kubernetes service or ServiceEntry.  Example: "lightstep.default.svc.cluster.local" or "bar/lightstep.example.com". |  | Required: \{\}   |
| `port` _integer_ | REQUIRED. Specifies the port of the service. |  | Required: \{\}   |
| `accessToken` _string_ | The Lightstep access token. |  |  |
| `maxTagLength` _integer_ | Optional. Controls the overall path length allowed in a reported span. NOTE: currently only controls max length of the path tag. |  |  |


#### MeshConfigExtensionProviderOpenCensusAgentTracingProvider



Defines configuration for an OpenCensus tracer writing to an OpenCensus backend.


WARNING: OpenCensusAgentTracingProviders should be used with extreme care. Configuration of
OpenCensus providers CANNOT be changed during the course of proxy's lifetime due to a limitation
in the implementation of OpenCensus driver in Envoy. This means only a single provider configuration
may be used for OpenCensus at any given time for a proxy or group of proxies AND that any change to the provider
configuration MUST be accompanied by a restart of all proxies that will use that configuration.


NOTE: Stackdriver tracing uses OpenCensus configuration under the hood and, as a result, cannot be used
alongside OpenCensus provider configuration.



_Appears in:_
- [MeshConfigExtensionProvider](#meshconfigextensionprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `service` _string_ | REQUIRED. Specifies the service for the OpenCensusAgent. The format is `[<Namespace>/]<Hostname>`. The specification of `<Namespace>` is required only when it is insufficient to unambiguously resolve a service in the service registry. The `<Hostname>` is a fully qualified host name of a service defined by the Kubernetes service or ServiceEntry.  Example: "ocagent.default.svc.cluster.local" or "bar/ocagent.example.com". |  | Required: \{\}   |
| `port` _integer_ | REQUIRED. Specifies the port of the service. |  | Required: \{\}   |
| `context` _[MeshConfigExtensionProviderOpenCensusAgentTracingProviderTraceContext](#meshconfigextensionprovideropencensusagenttracingprovidertracecontext) array_ | Specifies the set of context propagation headers used for distributed tracing. Default is `["W3C_TRACE_CONTEXT"]`. If multiple values are specified, the proxy will attempt to read each header for each request and will write all headers. |  | Enum: [UNSPECIFIED W3C_TRACE_CONTEXT GRPC_BIN CLOUD_TRACE_CONTEXT B3]   |
| `maxTagLength` _integer_ | Optional. Controls the overall path length allowed in a reported span. NOTE: currently only controls max length of the path tag. |  |  |




#### MeshConfigExtensionProviderOpenTelemetryTracingProvider



Defines configuration for an OpenTelemetry tracing backend. Istio 1.16.1 or higher is needed.



_Appears in:_
- [MeshConfigExtensionProvider](#meshconfigextensionprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `service` _string_ | REQUIRED. Specifies the OpenTelemetry endpoint that will receive OTLP traces. The format is `[<Namespace>/]<Hostname>`. The specification of `<Namespace>` is required only when it is insufficient to unambiguously resolve a service in the service registry. The `<Hostname>` is a fully qualified host name of a service defined by the Kubernetes service or ServiceEntry.  Example: "otlp.default.svc.cluster.local" or "bar/otlp.example.com". |  | Required: \{\}   |
| `port` _integer_ | REQUIRED. Specifies the port of the service. |  | Required: \{\}   |
| `maxTagLength` _integer_ | Optional. Controls the overall path length allowed in a reported span. NOTE: currently only controls max length of the path tag. |  |  |
| `http` _[MeshConfigExtensionProviderHttpService](#meshconfigextensionproviderhttpservice)_ | Optional. Specifies the configuration for exporting OTLP traces via HTTP. When empty, traces will be exported via gRPC.  The following example shows how to configure the OpenTelemetry ExtensionProvider to export via HTTP:  1. Add/change the OpenTelemetry extension provider in `MeshConfig` ```yaml - name: otel-tracing   opentelemetry:     port: 443     service: my.olly-backend.com     http:       path: "/api/otlp/traces"       timeout: 10s       headers:       - name: "my-custom-header"         value: "some value" ```  2. Deploy a `ServiceEntry` for the observability back-end ```yaml apiVersion: networking.istio.io/v1alpha3 kind: ServiceEntry metadata:   name: my-olly-backend spec:   hosts:   - my.olly-backend.com   ports:   - number: 443     name: https-port     protocol: HTTPS   resolution: DNS   location: MESH_EXTERNAL --- apiVersion: networking.istio.io/v1alpha3 kind: DestinationRule metadata:   name: my-olly-backend spec:   host: my.olly-backend.com   trafficPolicy:     portLevelSettings:     - port:         number: 443       tls:         mode: SIMPLE ``` |  |  |
| `grpc` _[MeshConfigExtensionProviderGrpcService](#meshconfigextensionprovidergrpcservice)_ | Optional. Specifies the configuration for exporting OTLP traces via GRPC. When empty, traces will check whether HTTP is set. If not, traces will use default GRPC configurations.  The following example shows how to configure the OpenTelemetry ExtensionProvider to export via GRPC:  1. Add/change the OpenTelemetry extension provider in `MeshConfig` ```yaml - name: opentelemetry   opentelemetry:     port: 8090     service: tracing.example.com     grpc:       timeout: 10s       initialMetadata:       - name: "Authentication"         value: "token-xxxxx" ```  2. Deploy a `ServiceEntry` for the observability back-end ```yaml apiVersion: networking.istio.io/v1alpha3 kind: ServiceEntry metadata:   name: tracing-grpc spec:   hosts:   - tracing.example.com   ports:   - number: 8090     name: grpc-port     protocol: GRPC   resolution: DNS   location: MESH_EXTERNAL ``` |  |  |
| `resourceDetectors` _[MeshConfigExtensionProviderResourceDetectors](#meshconfigextensionproviderresourcedetectors)_ | Optional. Specifies [Resource Detectors](https://opentelemetry.io/docs/specs/otel/resource/sdk/) to be used by the OpenTelemetry Tracer. When multiple resources are provided, they are merged according to the OpenTelemetry [Resource specification](https://opentelemetry.io/docs/specs/otel/resource/sdk/#merge).  The following example shows how to configure the Environment Resource Detector, that will read the attributes from the environment variable `OTEL_RESOURCE_ATTRIBUTES`:  ```yaml - name: otel-tracing   opentelemetry:     port: 443     service: my.olly-backend.com     resourceDetectors:       environment: \{\} ``` |  |  |
| `serviceAttributeEnrichment` _[MeshConfigExtensionProviderServiceAttributeEnrichment](#meshconfigextensionproviderserviceattributeenrichment)_ | Optional. Controls how service resource attributes are enriched in exported trace spans. When set to `OTEL_SEMANTIC_CONVENTIONS`, the service attributes (`service.name`, `service.namespace`, `service.version`, `service.instance.id`) will be populated following the OpenTelemetry semantic conventions for Kubernetes: https://opentelemetry.io/docs/specs/semconv/non-normative/k8s-attributes/#service-attributes  When not set or set to `ISTIO_CANONICAL`, Istio's default enrichment logic is used (controlled by `TracingServiceName` in `ProxyConfig`).  Example: ```yaml extensionProviders: - name: otel-tracing   opentelemetry:     port: 443     service: my.olly-backend.com     serviceAttributeEnrichment: OTEL_SEMANTIC_CONVENTIONS ``` |  | Enum: [ISTIO_CANONICAL OTEL_SEMANTIC_CONVENTIONS]   |
| `dynatraceSampler` _[MeshConfigExtensionProviderOpenTelemetryTracingProviderDynatraceSampler](#meshconfigextensionprovideropentelemetrytracingproviderdynatracesampler)_ | The Dynatrace adaptive traffic management (ATM) sampler.  Example configuration:  ```yaml - name: otel-tracing   opentelemetry:     port: 443     service: "\{your-environment-id\}.live.dynatrace.com"     http:       path: "/api/v2/otlp/v1/traces"       timeout: 10s       headers:         - name: "Authorization"           value: "Api-Token dt0c01."     resourceDetectors:       dynatrace: \{\}     dynatraceSampler:       tenant: "\{your-environment-id\}"       clusterId: 1234 |  |  |




#### MeshConfigExtensionProviderOpenTelemetryTracingProviderDynatraceSamplerDynatraceApi







_Appears in:_
- [MeshConfigExtensionProviderOpenTelemetryTracingProviderDynatraceSampler](#meshconfigextensionprovideropentelemetrytracingproviderdynatracesampler)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `service` _string_ | REQUIRED. Specifies the Dynatrace environment to obtain the sampling configuration. The format is `<Hostname>`, where `<Hostname>` is the fully qualified Dynatrace environment host name defined in the ServiceEntry.  Example: "\{your-environment-id\}.live.dynatrace.com". |  | Required: \{\}   |
| `port` _integer_ | REQUIRED. Specifies the port of the service. |  | Required: \{\}   |
| `http` _[MeshConfigExtensionProviderHttpService](#meshconfigextensionproviderhttpservice)_ | REQUIRED. Specifies sampling configuration URI. |  | Required: \{\}   |


#### MeshConfigExtensionProviderPrometheusMetricsProvider







_Appears in:_
- [MeshConfigExtensionProvider](#meshconfigextensionprovider)





#### MeshConfigExtensionProviderResourceDetectorsDynatraceResourceDetector



Dynatrace Resource Detector.
The resource detector reads from the Dynatrace enrichment files
and adds host/process related attributes to the OpenTelemetry resource.


See: [Enrich ingested data with Dynatrace-specific dimensions](https://docs.dynatrace.com/docs/shortlink/enrichment-files)



_Appears in:_
- [MeshConfigExtensionProviderResourceDetectors](#meshconfigextensionproviderresourcedetectors)



#### MeshConfigExtensionProviderResourceDetectorsEnvironmentResourceDetector



OpenTelemetry Environment Resource Detector.
The resource detector reads attributes from the environment variable `OTEL_RESOURCE_ATTRIBUTES`
and adds them to the OpenTelemetry resource.


See: [Resource specification](https://opentelemetry.io/docs/specs/otel/resource/sdk/#specifying-resource-information-via-an-environment-variable)



_Appears in:_
- [MeshConfigExtensionProviderResourceDetectors](#meshconfigextensionproviderresourcedetectors)



#### MeshConfigExtensionProviderSDSProvider



Defines configuration for an Gateway SDS provider.



_Appears in:_
- [MeshConfigExtensionProvider](#meshconfigextensionprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | REQUIRED. Specifies the name of the provider. This should be used to configure the Gateway SDS. |  | Required: \{\}   |
| `service` _string_ | REQUIRED. Specifies the service that implements the  SDS service. The format is `[<Namespace>/]<Hostname>`. The specification of `<Namespace>` is required only when it is insufficient to unambiguously resolve a service in the service registry. The `<Hostname>` is a fully qualified host name of a service defined by the Kubernetes service or ServiceEntry.  Example: "gateway-sds.foo.svc.cluster.local" or "bar/gateway-sds.example.com". |  | Required: \{\}   |
| `port` _integer_ | REQUIRED. Specifies the port of the service. |  | Required: \{\}   |


#### MeshConfigExtensionProviderServiceAttributeEnrichment

_Underlying type:_ _string_

ServiceAttributeEnrichment controls how service resource attributes
(such as `service.name`, `service.namespace`, `service.version`, and
`service.instance.id`) are populated in exported trace spans.

_Validation:_
- Enum: [ISTIO_CANONICAL OTEL_SEMANTIC_CONVENTIONS]

_Appears in:_
- [MeshConfigExtensionProviderOpenTelemetryTracingProvider](#meshconfigextensionprovideropentelemetrytracingprovider)

| Field | Description |
| --- | --- |
| `ISTIO_CANONICAL` | Use Istio's default service attribute enrichment logic. The service name is determined by the `TracingServiceName` setting in `ProxyConfig` (e.g., based on the `app` label, canonical name, etc.).  |
| `OTEL_SEMANTIC_CONVENTIONS` | Follow the OpenTelemetry semantic conventions for Kubernetes service attributes. The service attributes are calculated following the fallback chain defined in: https://opentelemetry.io/docs/specs/semconv/non-normative/k8s-attributes/#service-attributes The fallback chain for `service.name` is:   1. `resource.opentelemetry.io/service.name` annotation on the pod   2. `app.kubernetes.io/name` label   3. Name of the owning Kubernetes resource (Deployment, StatefulSet, etc.)   4. Pod name   5. Container name (if single container in the pod)   6. `unknown_service` The fallback chain for `service.namespace` is:   1. `resource.opentelemetry.io/service.namespace` annotation on the pod   2. Kubernetes namespace name The fallback chain for `service.version` is:   1. `resource.opentelemetry.io/service.version` annotation on the pod   2. `app.kubernetes.io/version` label The fallback chain for `service.instance.id` is:   1. `resource.opentelemetry.io/service.instance.id` annotation on the pod   2. Pod UID  |


#### MeshConfigExtensionProviderSkyWalkingTracingProvider



Defines configuration for a SkyWalking tracer.



_Appears in:_
- [MeshConfigExtensionProvider](#meshconfigextensionprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `service` _string_ | REQUIRED. Specifies the service for the SkyWalking receiver. The format is `[<Namespace>/]<Hostname>`. The specification of `<Namespace>` is required only when it is insufficient to unambiguously resolve a service in the service registry. The `<Hostname>` is a fully qualified host name of a service defined by the Kubernetes service or ServiceEntry.  Example: "skywalking.default.svc.cluster.local" or "bar/skywalking.example.com". |  | Required: \{\}   |
| `port` _integer_ | REQUIRED. Specifies the port of the service. |  | Required: \{\}   |
| `accessToken` _string_ | Optional. The SkyWalking OAP access token. |  |  |


#### MeshConfigExtensionProviderStackdriverProvider



Defines configuration for Stackdriver.


WARNING: Stackdriver tracing uses OpenCensus configuration under the hood and, as a result, cannot be used
alongside any OpenCensus provider configuration. This is due to a limitation in the implementation of OpenCensus
driver in Envoy.



_Appears in:_
- [MeshConfigExtensionProvider](#meshconfigextensionprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `maxTagLength` _integer_ | Optional. Controls the overall path length allowed in a reported span. NOTE: currently only controls max length of the path tag. |  |  |
| `logging` _[MeshConfigExtensionProviderStackdriverProviderLogging](#meshconfigextensionproviderstackdriverproviderlogging)_ | Optional. Controls Stackdriver logging behavior. |  |  |




#### MeshConfigExtensionProviderZipkinTracingProvider



Defines configuration for a Zipkin tracer.



_Appears in:_
- [MeshConfigExtensionProvider](#meshconfigextensionprovider)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `service` _string_ | REQUIRED. Specifies the service that the Zipkin API. The format is `[<Namespace>/]<Hostname>`. The specification of `<Namespace>` is required only when it is insufficient to unambiguously resolve a service in the service registry. The `<Hostname>` is a fully qualified host name of a service defined by the Kubernetes service or ServiceEntry.  Example: "zipkin.default.svc.cluster.local" or "bar/zipkin.example.com". |  | Required: \{\}   |
| `port` _integer_ | REQUIRED. Specifies the port of the service. |  | Required: \{\}   |
| `maxTagLength` _integer_ | Optional. Controls the overall path length allowed in a reported span. NOTE: currently only controls max length of the path tag. |  |  |
| `enable64bitTraceId` _boolean_ | Optional. A 128 bit trace id will be used in Istio. If true, will result in a 64 bit trace id being used. |  |  |
| `path` _string_ | Optional. Specifies the endpoint of Zipkin API. The default value is "/api/v2/spans". |  |  |
| `traceContextOption` _[MeshConfigExtensionProviderZipkinTracingProviderTraceContextOption](#meshconfigextensionproviderzipkintracingprovidertracecontextoption)_ | Optional. Determines which trace context format to use for trace header extraction and propagation. This controls both downstream request header extraction and upstream request header injection. The default value is USE_B3 to maintain backward compatibility. |  | Enum: [USE_B3 USE_B3_WITH_W3C_PROPAGATION]   |
| `timeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | Optional. The timeout for the HTTP request to the Zipkin collector. If not specified, the default timeout from Envoy's configuration will be used (which is 5 seconds currently). |  |  |
| `headers` _[MeshConfigExtensionProviderHttpHeader](#meshconfigextensionproviderhttpheader) array_ | Optional. Additional HTTP headers to include in the request to the Zipkin collector. These headers will be added to the HTTP request when sending spans to the collector. |  |  |


#### MeshConfigExtensionProviderZipkinTracingProviderTraceContextOption

_Underlying type:_ _string_

Available trace context options for handling different trace header formats.

_Validation:_
- Enum: [USE_B3 USE_B3_WITH_W3C_PROPAGATION]

_Appears in:_
- [MeshConfigExtensionProviderZipkinTracingProvider](#meshconfigextensionproviderzipkintracingprovider)

| Field | Description |
| --- | --- |
| `USE_B3` | Use B3 headers only (default behavior).  |
| `USE_B3_WITH_W3C_PROPAGATION` | Enable B3 and W3C dual header support: - For downstream: Extract from B3 headers first, fallback to W3C traceparent if B3 is unavailable. - For upstream: Inject both B3 and W3C traceparent headers. When this option is NOT set, only B3 headers are used for both extraction and injection.  |


#### MeshConfigH2UpgradePolicy

_Underlying type:_ _string_

Default Policy for upgrading http1.1 connections to http2.

_Validation:_
- Enum: [DO_NOT_UPGRADE UPGRADE]

_Appears in:_
- [MeshConfig](#meshconfig)

| Field | Description |
| --- | --- |
| `DO_NOT_UPGRADE` | Do not upgrade connections to http2.  |
| `UPGRADE` | Upgrade the connections to http2.  |


#### MeshConfigInboundTrafficPolicy







_Appears in:_
- [MeshConfig](#meshconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `mode` _[MeshConfigInboundTrafficPolicyMode](#meshconfiginboundtrafficpolicymode)_ |  |  | Enum: [PASSTHROUGH LOCALHOST]   |


#### MeshConfigInboundTrafficPolicyMode

_Underlying type:_ _string_



_Validation:_
- Enum: [PASSTHROUGH LOCALHOST]

_Appears in:_
- [MeshConfigInboundTrafficPolicy](#meshconfiginboundtrafficpolicy)

| Field | Description |
| --- | --- |
| `PASSTHROUGH` | inbound traffic will be passed through to the destination listening on Pod IP. This matches the behavior without Istio enabled at all allowing proxy to be transparent.  |
| `LOCALHOST` | inbound traffic will be sent to the destinations listening on localhost.  |


#### MeshConfigIngressControllerMode

_Underlying type:_ _string_



_Validation:_
- Enum: [UNSPECIFIED OFF DEFAULT STRICT]

_Appears in:_
- [MeshConfig](#meshconfig)

| Field | Description |
| --- | --- |
| `UNSPECIFIED` | Unspecified Istio ingress controller.  |
| `OFF` | Disables Istio ingress controller.  |
| `DEFAULT` | Istio ingress controller will act on ingress resources that do not contain any annotation or whose annotations match the value specified in the ingressClass parameter described earlier. Use this mode if Istio ingress controller will be the default ingress controller for the entire Kubernetes cluster.  |
| `STRICT` | Istio ingress controller will only act on ingress resources whose annotations match the value specified in the ingressClass parameter described earlier. Use this mode if Istio ingress controller will be a secondary ingress controller (e.g., in addition to a cloud-provided ingress controller).  |


#### MeshConfigOutboundTrafficPolicy



`OutboundTrafficPolicy` sets the default behavior of the sidecar for
handling unknown outbound traffic from the application.



_Appears in:_
- [MeshConfig](#meshconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `mode` _[MeshConfigOutboundTrafficPolicyMode](#meshconfigoutboundtrafficpolicymode)_ |  |  | Enum: [REGISTRY_ONLY ALLOW_ANY ALLOW_ANY_DYNAMIC_DNS]   |
| `tls` _[ClientTLSSettings](#clienttlssettings)_ | TLS settings for client connections to unknown destinations. Applicable only when mode is set to `ALLOW_ANY_DYNAMIC_DNS`. |  |  |


#### MeshConfigOutboundTrafficPolicyMode

_Underlying type:_ _string_



_Validation:_
- Enum: [REGISTRY_ONLY ALLOW_ANY ALLOW_ANY_DYNAMIC_DNS]

_Appears in:_
- [MeshConfigOutboundTrafficPolicy](#meshconfigoutboundtrafficpolicy)

| Field | Description |
| --- | --- |
| `REGISTRY_ONLY` | In `REGISTRY_ONLY` mode, unknown outbound traffic will be dropped. Traffic destinations must be explicitly declared into the service registry through `ServiceEntry` configurations. Note: Istio [does not offer an outbound traffic security policy](https://istio.io/latest/docs/ops/best-practices/security/#understand-traffic-capture-limitations). This option does not act as one, or as any form of an outbound firewall. Instead, this option exists primarily to offer users a way to detect missing `ServiceEntry` configurations by explicitly failing.  |
| `ALLOW_ANY` | In `ALLOW_ANY` mode, any traffic to unknown destinations will be allowed. Unknown destination traffic will have limited functionality, however, such as reduced observability. This mode allows users that do not have all possible egress destinations registered through `ServiceEntry` configurations to still connect to arbitrary destinations.  |
| `ALLOW_ANY_DYNAMIC_DNS` | In `ALLOW_ANY_DYNAMIC_DNS` mode, traffic to unknown destinations will be allowed via dynamic DNS resolution. This mode allows users that do not have all possible egress destinations registered through `ServiceEntry` configurations to still connect to arbitrary destinations. Client TLS settings can be configured for connections to such destinations. This mode cannot be used at the Sidecar level.  |


#### MeshConfigProxyConfig



ProxyConfig defines variables for individual Envoy instances. This can be configured on a per-workload basis
as well as by the mesh-wide defaults.
To set the mesh-wide defaults, configure the `defaultConfig` section of `meshConfig`. For example:


```
meshConfig:
  defaultConfig:
    discoveryAddress: istiod:15012
```


This can also be configured on a per-workload basis by configuring the `proxy.istio.io/config` annotation on the pod. For example:


```
annotations:
  proxy.istio.io/config: |
    discoveryAddress: istiod:15012
```


If both are configured, the two are merged with per field semantics; the field set in annotation will fully replace the field from mesh config defaults.
This is different than a deep merge provided by protobuf.
For example, `"tracing": { "sampling": 5 }` would completely override a setting configuring a tracing provider
such as `"tracing": { "zipkin": { "address": "..." } }`.


Note: fields in ProxyConfig are not dynamically configured; changes will require restart of workloads to take effect.



_Appears in:_
- [MeshConfig](#meshconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `configPath` _string_ | Path to the generated configuration file directory. Proxy agent generates the actual configuration and stores it in this directory. |  |  |
| `binaryPath` _string_ | Path to the proxy binary |  |  |
| `serviceCluster` _string_ | Service cluster defines the name for the `service_cluster` that is shared by all Envoy instances. This setting corresponds to `--service-cluster` flag in Envoy.  In a typical Envoy deployment, the `service-cluster` flag is used to identify the caller, for source-based routing scenarios.  Since Istio does not assign a local `service/service` version to each Envoy instance, the name is same for all of them.  However, the source/caller's identity (e.g., IP address) is encoded in the `--service-node` flag when launching Envoy.  When the RDS service receives API calls from Envoy, it uses the value of the `service-node` flag to compute routes that are relative to the service instances located at that IP address. |  |  |
| `tracingServiceName` _[ProxyConfigTracingServiceName](#proxyconfigtracingservicename)_ | Used by Envoy proxies to assign the values for the service names in trace spans. |  | Enum: [APP_LABEL_AND_NAMESPACE CANONICAL_NAME_ONLY CANONICAL_NAME_AND_NAMESPACE]   |
| `drainDuration` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | restart. MUST be >=1s (e.g., _1s/1m/1h_) Default drain duration is `45s`. |  |  |
| `discoveryAddress` _string_ | Address of the discovery service exposing xDS with mTLS connection. The inject configuration may override this value. |  |  |
| `zipkinAddress` _string_ | Address of the Zipkin service (e.g. _zipkin:9411_). DEPRECATED: Use [tracing][istio.mesh.v1alpha1.ProxyConfig.tracing] instead.  Deprecated: Marked as deprecated in mesh/v1alpha1/proxy.proto. |  |  |
| `statsdUdpAddress` _string_ | IP Address and Port of a statsd UDP listener (e.g. `10.75.241.127:9125`). |  |  |
| `proxyAdminPort` _integer_ | Port on which Envoy should listen for administrative commands. Default port is `15000`. |  |  |
| `controlPlaneAuthPolicy` _[AuthenticationPolicy](#authenticationpolicy)_ | AuthenticationPolicy defines how the proxy is authenticated when it connects to the control plane. Default is set to `MUTUAL_TLS`. |  | Enum: [NONE MUTUAL_TLS INHERIT]   |
| `customConfigFile` _string_ | File path of custom proxy configuration, currently used by proxies in front of istiod. |  |  |
| `statNameLength` _integer_ | Maximum length of name field in Envoy's metrics. The length of the name field is determined by the length of a name field in a service and the set of labels that comprise a particular version of the service. The default value is set to 189 characters. Envoy's internal metrics take up 67 characters, for a total of 256 character name per metric. Increase the value of this field if you find that the metrics from Envoys are truncated. |  |  |
| `concurrency` _integer_ | The number of worker threads to run. If unset, which is recommended, this will be automatically determined based on CPU requests/limits. If set to 0, all cores on the machine will be used, ignoring CPU requests or limits. This can lead to major performance issues if CPU limits are also set. |  |  |
| `proxyBootstrapTemplatePath` _string_ | Path to the proxy bootstrap template file |  |  |
| `interceptionMode` _[ProxyConfigInboundInterceptionMode](#proxyconfiginboundinterceptionmode)_ | The mode used to redirect inbound traffic to Envoy. |  | Enum: [REDIRECT TPROXY NONE]   |
| `tracing` _[Tracing](#tracing)_ | Tracing configuration to be used by the proxy. |  |  |
| `envoyAccessLogService` _[RemoteService](#remoteservice)_ | Address of the service to which access logs from Envoys should be sent. (e.g. `accesslog-service:15000`). See [Access Log Service](https://www.envoyproxy.io/docs/envoy/latest/api-v2/config/accesslog/v2/als.proto) for details about Envoy's gRPC Access Log Service API. |  |  |
| `envoyMetricsService` _[RemoteService](#remoteservice)_ | Address of the Envoy Metrics Service implementation (e.g. `metrics-service:15000`). See [Metric Service](https://www.envoyproxy.io/docs/envoy/latest/api-v2/config/metrics/v2/metrics_service.proto) for details about Envoy's Metrics Service API. |  |  |
| `proxyMetadata` _object (keys:string, values:string)_ | Additional environment variables for the proxy. Names starting with `ISTIO_META_` will be included in the generated bootstrap and sent to the XDS server. |  |  |
| `runtimeValues` _object (keys:string, values:string)_ | Envoy [runtime configuration](https://www.envoyproxy.io/docs/envoy/latest/intro/arch_overview/operations/runtime) to set during bootstrapping. This enables setting experimental, unsafe, unsupported, and deprecated features that should be used with extreme caution. |  |  |
| `statusPort` _integer_ | Port on which the agent should listen for administrative commands such as readiness probe. Default is set to port `15020`. |  |  |
| `extraStatTags` _string array_ | An additional list of tags to extract from the in-proxy Istio telemetry. These extra tags can be added by configuring the telemetry extension. Each additional tag needs to be present in this list. Extra tags emitted by the telemetry extensions must be listed here so that they can be processed and exposed as Prometheus metrics. Deprecated: `istio.stats` is a native filter now, this field is no longer needed. |  |  |
| `gatewayTopology` _[Topology](#topology)_ | Topology encapsulates the configuration which describes where the proxy is located i.e. behind a (or N) trusted proxy (proxies) or directly exposed to the internet. This configuration only effects gateways and is applied to all the gateways in the cluster unless overridden via annotations of the gateway workloads. |  |  |
| `terminationDrainDuration` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | The amount of time allowed for connections to complete on proxy shutdown. On receiving `SIGTERM` or `SIGINT`, `istio-agent` tells the active Envoy to start gracefully draining, discouraging any new connections and allowing existing connections to complete. It then sleeps for the `terminationDrainDuration` and then kills any remaining active Envoy processes. If not set, a default of `5s` will be applied. |  |  |
| `meshId` _string_ | The unique identifier for the [service mesh](https://istio.io/docs/reference/glossary/#service-mesh) All control planes running in the same service mesh should specify the same mesh ID. Mesh ID is used to label telemetry reports for cases where telemetry from multiple meshes is mixed together. |  |  |
| `readinessProbe` _[Probe](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#probe-v1-core)_ | VM Health Checking readiness probe. This health check config exactly mirrors the kubernetes readiness probe configuration both in schema and logic. Only one health check method of 3 can be set at a time. |  |  |
| `proxyStatsMatcher` _[ProxyConfigProxyStatsMatcher](#proxyconfigproxystatsmatcher)_ | Proxy stats matcher defines configuration for reporting custom Envoy stats. To reduce memory and CPU overhead from Envoy stats system, Istio proxies by default create and expose only a subset of Envoy stats. This option is to control creation of additional Envoy stats with prefix, suffix, and regex expressions match on the name of the stats. This replaces the stats inclusion annotations (`sidecar.istio.io/statsInclusionPrefixes`, `sidecar.istio.io/statsInclusionRegexps`, and `sidecar.istio.io/statsInclusionSuffixes`). For example, to enable stats for circuit breakers, request retries, upstream connections, and request timeouts, you can specify stats matcher as follows: ```yaml proxyStatsMatcher:   inclusionRegexps:     - .*outlier_detection.*     - .*upstream_rq_retry.*     - .*upstream_cx_.*   inclusionSuffixes:     - upstream_rq_timeout ``` Note including more Envoy stats might increase number of time series collected by prometheus significantly. Care needs to be taken on Prometheus resource provision and configuration to reduce cardinality. |  |  |
| `holdApplicationUntilProxyStarts` _boolean_ | Boolean flag for enabling/disabling the holdApplicationUntilProxyStarts behavior. This feature adds hooks to delay application startup until the pod proxy is ready to accept traffic, mitigating some startup race conditions. Default value is 'false'. |  |  |
| `caCertificatesPem` _string array_ | The PEM data of the extra root certificates for workload-to-workload communication. This includes the certificates defined in MeshConfig and any other certificates that Istiod uses as CA. The plugin certificates (the 'cacerts' secret), self-signed certificates (the 'istio-ca-secret' secret) are added automatically by Istiod. |  |  |
| `image` _[ProxyImage](#proxyimage)_ | Specifies the details of the proxy image. |  |  |
| `privateKeyProvider` _[PrivateKeyProvider](#privatekeyprovider)_ | Specifies the details of the Private Key Provider configuration for gateway and sidecar proxies. |  |  |
| `proxyHeaders` _[ProxyConfigProxyHeaders](#proxyconfigproxyheaders)_ | Define the set of headers to add/modify for HTTP request/responses.  To enable an optional header, simply set the field. If no specific configuration is required, an empty object (`\{\}`) will enable it. Note: currently all headers are enabled by default.  Below shows an example of customizing the `server` header and disabling the `X-Envoy-Attempt-Count` header:  ```yaml proxyHeaders:   server:     value: "my-custom-server"   # Explicitly enable Request IDs.   # As this is the default, this has no effect.   requestId: \{\}   attemptCount:     disabled: true ```  Below shows an example of preserving the header case for HTTP 1.x requests  ```yaml proxyHeaders:   preserveHttp1HeaderCase: true ```  Some headers are enabled by default, and require explicitly disabling. See below for an example of disabling all default-enabled headers:  ```yaml proxyHeaders:   forwardedClientCert: SANITIZE   server:     disabled: true   requestId:     disabled: true   attemptCount:     disabled: true   envoyDebugHeaders:     disabled: true   metadataExchangeHeaders:     mode: IN_MESH ``` |  |  |
| `fileFlushInterval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | File flush interval for envoy flushes buffers to disk in milliseconds. The duration needs to be set to a value greater than or equal to 1 millisecond. Default is 1000ms. Optional. |  |  |
| `fileFlushMinSizeKb` _integer_ | File flush buffer size for envoy flushes buffers to disk in kilobytes. Defaults to 64. Optional. |  |  |
| `statsCompression` _boolean_ | Offer HTTP compression for stats Defaults to true. Optional. |  |  |
| `connectionSettings` _[ProxyConfigConnectionSettings](#proxyconfigconnectionsettings)_ | Connection handling settings for this proxy, including buffer limits, timeouts, HTTP/2 tuning, header/path normalization, and connection limits. Use `profile` within this message to apply a recommended set of defaults. |  |  |


#### MeshConfigProxyPathNormalization







_Appears in:_
- [MeshConfig](#meshconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `normalization` _[MeshConfigProxyPathNormalizationNormalizationType](#meshconfigproxypathnormalizationnormalizationtype)_ |  |  | Enum: [DEFAULT NONE BASE MERGE_SLASHES DECODE_AND_MERGE_SLASHES]   |


#### MeshConfigProxyPathNormalizationNormalizationType

_Underlying type:_ _string_



_Validation:_
- Enum: [DEFAULT NONE BASE MERGE_SLASHES DECODE_AND_MERGE_SLASHES]

_Appears in:_
- [MeshConfigProxyPathNormalization](#meshconfigproxypathnormalization)

| Field | Description |
| --- | --- |
| `DEFAULT` | Apply default normalizations. Currently, this is BASE.  |
| `NONE` | No normalization, paths are used as is.  |
| `BASE` | Normalize according to [RFC 3986](https://tools.ietf.org/html/rfc3986). For Envoy proxies, this is the [`normalize_path`](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/filters/network/http_connection_manager/v3/http_connection_manager.proto.html) option. For example, `/a/../b` normalizes to `/b`.  |
| `MERGE_SLASHES` | In addition to the `BASE` normalization, consecutive slashes are also merged. For example, `/a//b` normalizes to `a/b`.  |
| `DECODE_AND_MERGE_SLASHES` | In addition to normalization in `MERGE_SLASHES`, slash characters are UTF-8 decoded (case insensitive) prior to merging. This means `%2F`, `%2f`, `%5C`, and `%5c` sequences in the request path will be rewritten to `/` or `\`. For example, `/a%2f/b` normalizes to `a/b`.  |


#### MeshConfigServiceScopeConfigs



Configuration for ambient mode multicluster service scope. This setting allows mesh administrators
to define the criteria by which the cluster's control plane determines which services in other
clusters in the mesh are treated as global (accessible across multiple clusters) versus local
(restricted to a single cluster). The configuration can be applied to services based on namespace
and/or other matching criteria. This is particularly  useful in multicluster service mesh deployments
to control service visibility and access across clusters. This API is not intended to enforce
security policies. Resources like DestinationRules should be used to enforce authorization policies.
If a service matches a global service scope selector, the service's endpoints will be globally
exposed. If a service is locally scoped, its endpoints will only be exposed to local cluster
services.


For example, the following configures the scope of all services with the "istio.io/global" label
in matching namespaces to be available globally:


```yaml
serviceScopeConfigs:
  - namespaceSelector:
    matchExpressions:
  - key: istio.io/global
    operator: In
    values: [true]
    servicesSelector:
    matchExpressions:
  - key: istio.io/global
    operator: Exists
    scope: GLOBAL
```



_Appears in:_
- [MeshConfig](#meshconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `namespaceSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#labelselector-v1-meta)_ | Match expression for namespaces. |  |  |
| `servicesSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#labelselector-v1-meta)_ | Match expression for serivces. |  |  |
| `scope` _[MeshConfigServiceScopeConfigsScope](#meshconfigservicescopeconfigsscope)_ | Specifics the available scope for matching services. |  | Enum: [LOCAL GLOBAL]   |


#### MeshConfigServiceScopeConfigsScope

_Underlying type:_ _string_

The scope of the matching service. Used to determine if the service is available locally
(cluster local) or globally (mesh-wide).

_Validation:_
- Enum: [LOCAL GLOBAL]

_Appears in:_
- [MeshConfigServiceScopeConfigs](#meshconfigservicescopeconfigs)

| Field | Description |
| --- | --- |
| `LOCAL` |  |
| `GLOBAL` |  |




#### MeshConfigServiceSettingsSettings



Settings for the selected services.



_Appears in:_
- [MeshConfigServiceSettings](#meshconfigservicesettings)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `clusterLocal` _boolean_ | If true, specifies that the client and service endpoints must reside in the same cluster. By default, in multi-cluster deployments, the Istio control plane assumes all service endpoints to be reachable from any client in any of the clusters which are part of the mesh. This configuration option limits the set of service endpoints visible to a client to be cluster scoped.  There are some common scenarios when this can be useful:    - A service (or group of services) is inherently local to the cluster and has local storage     for that cluster. For example, the kube-system namespace (e.g. the Kube API Server).   - A mesh administrator wants to slowly migrate services to Istio. They might start by first     having services cluster-local and then slowly transition them to mesh-wide. They could do     this service-by-service (e.g. mysvc.myns.svc.cluster.local) or as a group     (e.g. *.myns.svc.cluster.local).  By default Istio will consider kubernetes.default.svc (i.e. the API Server) as well as all services in the kube-system namespace to be cluster-local, unless explicitly overridden here. |  |  |


#### MeshConfigTLSConfig







_Appears in:_
- [MeshConfig](#meshconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `minProtocolVersion` _[MeshConfigTLSConfigTLSProtocol](#meshconfigtlsconfigtlsprotocol)_ | Optional: the minimum TLS protocol version. The default minimum TLS version will be TLS 1.2. As servers may not be Envoy and be set to TLS 1.2 (e.g., workloads using mTLS without sidecars), the minimum TLS version for clients may also be TLS 1.2. In the current Istio implementation, the maximum TLS protocol version is TLS 1.3. |  | Enum: [TLS_AUTO TLSV1_2 TLSV1_3]   |
| `ecdhCurves` _string array_ | Optional: If specified, the TLS connection will only support the specified ECDH curves for the DH key exchange. If not specified, the default curves enforced by Envoy will be used. For details about the default curves, refer to [Ecdh Curves](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/transport_sockets/tls/v3/common.proto). |  |  |
| `cipherSuites` _string array_ | Optional: If specified, the TLS connection will only support the specified cipher list when negotiating TLS 1.0-1.2. If not specified, the following cipher suites will be used: ``` ECDHE-ECDSA-AES256-GCM-SHA384 ECDHE-RSA-AES256-GCM-SHA384 ECDHE-ECDSA-AES128-GCM-SHA256 ECDHE-RSA-AES128-GCM-SHA256 AES256-GCM-SHA384 AES128-GCM-SHA256 ``` |  |  |
| `signatureAlgorithms` _string array_ | Optional: If specified, the TLS connection will only support the specified signature algorithms, in order of preference. This list replaces the default list, so it must contain every algorithm needed. If not specified, the default signature algorithms enforced by Envoy will be used. For the default and supported values, refer to [Signature Algorithms](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/transport_sockets/tls/v3/common.proto#envoy-v3-api-field-extensions-transport-sockets-tls-v3-tlsparameters-signature-algorithms). |  |  |


#### MeshConfigTLSConfigTLSProtocol

_Underlying type:_ _string_

TLS protocol versions.

_Validation:_
- Enum: [TLS_AUTO TLSV1_2 TLSV1_3]

_Appears in:_
- [MeshConfigTLSConfig](#meshconfigtlsconfig)

| Field | Description |
| --- | --- |
| `TLS_AUTO` | Automatically choose the optimal TLS version.  |
| `TLSV1_2` | TLS version 1.2  |
| `TLSV1_3` | TLS version 1.3  |




#### MultiClusterConfig



MultiClusterConfig specifies the Configuration for Istio mesh across multiple clusters through the istio gateways.



_Appears in:_
- [GlobalConfig](#globalconfig)
- [ZTunnelConfig](#ztunnelconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enables the connection between two kubernetes clusters via their respective ingressgateway services. Use if the pods in each cluster cannot directly talk to one another. |  |  |
| `clusterName` _string_ | The name of the cluster this installation will run in. This is required for sidecar injection to properly label proxies |  |  |
| `globalDomainSuffix` _string_ | The suffix for global service names. |  |  |
| `includeEnvoyFilter` _boolean_ | Enable envoy filter to translate `globalDomainSuffix` to cluster local suffix for cross cluster communication. |  |  |


#### Network



Network provides information about the endpoints in a routable L3
network. A single routable L3 network can have one or more service
registries. Note that the network has no relation to the locality of the
endpoint. The endpoint locality will be obtained from the service
registry.



_Appears in:_
- [GlobalConfig](#globalconfig)
- [MeshNetworks](#meshnetworks)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `endpoints` _[NetworkNetworkEndpoints](#networknetworkendpoints) array_ | The list of endpoints in the network (obtained through the constituent service registries or from CIDR ranges). All endpoints in the network are directly accessible to one another. |  |  |
| `gateways` _[NetworkIstioNetworkGateway](#networkistionetworkgateway) array_ | Set of gateways associated with the network. |  |  |


#### NetworkIstioNetworkGateway



The gateway associated with this network. Traffic from remote networks
will arrive at the specified gateway:port. All incoming traffic must
use mTLS.



_Appears in:_
- [Network](#network)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `registryServiceName` _string_ | A fully qualified domain name of the gateway service.  istiod will lookup the service from the service registries in the network and obtain the endpoint IPs of the gateway from the service registry. Note that while the service name is a fully qualified domain name, it need not be resolvable outside the orchestration platform for the registry. e.g., this could be istio-ingressgateway.istio-system.svc.cluster.local. |  |  |
| `address` _string_ | IP address or externally resolvable DNS address associated with the gateway. |  |  |
| `port` _integer_ |  |  |  |
| `locality` _string_ | The locality associated with an explicitly specified gateway (i.e. ip) |  |  |


#### NetworkNetworkEndpoints



NetworkEndpoints describes how the network associated with an endpoint
should be inferred. An endpoint will be assigned to a network based on
the following rules:


1. Implicitly: If the registry explicitly provides information about
the network to which the endpoint belongs to. In some cases, its
possible to indicate the network associated with the endpoint by
adding the `ISTIO_META_NETWORK` environment variable to the sidecar.


2. Explicitly:


  a. By matching the registry name with one of the "fromRegistry"
  in the mesh config. A "fromRegistry" can only be assigned to a
  single network.


  b. By matching the IP against one of the CIDR ranges in a mesh
  config network. The CIDR ranges must not overlap and be assigned to
  a single network.


(2) will override (1) if both are present.



_Appears in:_
- [Network](#network)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `fromCidr` _string_ | A CIDR range for the set of endpoints in this network. The CIDR ranges for endpoints from different networks must not overlap. |  |  |
| `fromRegistry` _string_ | Add all endpoints from the specified registry into this network. The names of the registries should correspond to the kubeconfig file name inside the secret that was used to configure the registry (Kubernetes multicluster) or supplied by MCP server. |  |  |


#### NetworkPolicyConfig



Configuration for NetworkPolicy



_Appears in:_
- [CNIGlobalConfig](#cniglobalconfig)
- [GlobalConfig](#globalconfig)
- [ZTunnelGlobalConfig](#ztunnelglobalconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Controls whether default NetworkPolicy resources will be created. |  |  |




#### OutboundTrafficPolicyConfigMode

_Underlying type:_ _string_

Specifies the sidecar's default behavior when handling outbound traffic from the application.

_Validation:_
- Enum: [ALLOW_ANY REGISTRY_ONLY]

_Appears in:_
- [OutboundTrafficPolicyConfig](#outboundtrafficpolicyconfig)

| Field | Description |
| --- | --- |
| `ALLOW_ANY` | Outbound traffic to unknown destinations will be allowed, in case there are no services or ServiceEntries for the destination port  |
| `REGISTRY_ONLY` | Restrict outbound traffic to services defined in the service registry as well as those defined through ServiceEntries  |


#### OutlierDetection



A Circuit breaker implementation that tracks the status of each
individual host in the upstream service.  Applicable to both HTTP and
TCP services.  For HTTP services, hosts that continually return 5xx
errors for API calls are ejected from the pool for a pre-defined period
of time. For TCP services, connection timeouts or connection
failures to a given host counts as an error when measuring the
consecutive errors metric. See Envoy's [outlier
detection](https://www.envoyproxy.io/docs/envoy/latest/intro/arch_overview/upstream/outlier)
for more details.


**Note:** Istio's default mesh configuration enables locality load balancing
(`localityLbSetting.enabled: true`). As a result, configuring
`OutlierDetection` in a `DestinationRule` will automatically activate
locality-aware failover behavior — Envoy uses the outlier detection state to
determine when endpoints are unhealthy and should be failed over to the next
locality. To suppress this implicit failover, explicitly set
`localityLbSetting.enabled: false` in the `DestinationRule`'s load balancer
settings.


The following rule sets a connection pool size of 100 HTTP1 connections
with no more than 10 req/connection to the "reviews" service. In addition,
it sets a limit of 1000 concurrent HTTP/2 requests and configures upstream
hosts to be scanned every 5 mins so that any host that fails 7 consecutive
times with a 502, 503, or 504 error code will be ejected for 15 minutes.


```yaml
apiVersion: networking.istio.io/v1
kind: DestinationRule
metadata:
  name: reviews-cb-policy
spec:
  host: reviews.prod.svc.cluster.local
  trafficPolicy:
    connectionPool:
      tcp:
        maxConnections: 100
      http:
        http2MaxRequests: 1000
        maxRequestsPerConnection: 10
    outlierDetection:
      consecutive5xxErrors: 7
      interval: 5m
      baseEjectionTime: 15m
```



_Appears in:_
- [MeshConfigDefaultTrafficPolicy](#meshconfigdefaulttrafficpolicy)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `splitExternalLocalOriginErrors` _boolean_ | Determines whether to distinguish local origin failures from external errors. If set to true `consecutiveLocalOriginFailures` is taken into account for outlier detection calculations. This should be used when you want to derive the outlier detection status based on the errors seen locally such as failure to connect, timeout while connecting etc. rather than the status code returned by upstream service. This is especially useful when the upstream service explicitly returns a 5xx for some requests and you want to ignore those responses from upstream service while determining the outlier detection status of a host. Defaults to false. |  |  |
| `consecutiveLocalOriginFailures` _integer_ | The number of consecutive locally originated failures before ejection occurs. Defaults to 5. Parameter takes effect only when `splitExternalLocalOriginErrors` is set to true. |  |  |
| `consecutiveGatewayErrors` _integer_ | Number of gateway errors before a host is ejected from the connection pool. When the upstream host is accessed over HTTP, a 502, 503, or 504 return code qualifies as a gateway error. When the upstream host is accessed over an opaque TCP connection, connect timeouts and connection error/failure events qualify as a gateway error. This feature is disabled by default or when set to the value 0.  Note that `consecutiveGatewayErrors` and `consecutive5xxErrors` can be used separately or together. Because the errors counted by `consecutiveGatewayErrors` are also included in `consecutive5xxErrors`, if the value of `consecutiveGatewayErrors` is greater than or equal to the value of `consecutive5xxErrors`, `consecutiveGatewayErrors` will have no effect. |  |  |
| `consecutive5xxErrors` _integer_ | Number of 5xx errors before a host is ejected from the connection pool. When the upstream host is accessed over an opaque TCP connection, connect timeouts, connection error/failure and request failure events qualify as a 5xx error. This feature defaults to 5 but can be disabled by setting the value to 0.  Note that `consecutiveGatewayErrors` and `consecutive5xxErrors` can be used separately or together. Because the errors counted by `consecutiveGatewayErrors` are also included in `consecutive5xxErrors`, if the value of `consecutiveGatewayErrors` is greater than or equal to the value of `consecutive5xxErrors`, `consecutiveGatewayErrors` will have no effect.  Because this threshold only counts *consecutive* failures, a host whose errors are interleaved with successful requests may never reach it even if its overall failure rate is high, e.g. a host that fails every other request will never accumulate 5 consecutive errors. Use `failurePercentageThreshold` to eject hosts based on failure rate over the analysis `interval` instead of requiring consecutive failures. |  |  |
| `interval` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | Time interval between ejection sweep analysis. format: 1h/1m/1s/1ms. MUST be >=1ms. Default is 10s. |  |  |
| `baseEjectionTime` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | Minimum ejection duration. A host will remain ejected for a period equal to the product of minimum ejection duration and the number of times the host has been ejected. This technique allows the system to automatically increase the ejection period for unhealthy upstream servers. format: 1h/1m/1s/1ms. MUST be >=1ms. Default is 30s. |  |  |
| `maxEjectionPercent` _integer_ | Maximum % of hosts in the load balancing pool for the upstream service that can be ejected. Defaults to 10%. |  |  |
| `minHealthPercent` _integer_ | Outlier detection will be enabled as long as the associated load balancing pool has at least `minHealthPercent` hosts in healthy mode. When the percentage of healthy hosts in the load balancing pool drops below this threshold, outlier detection will be disabled and the proxy will load balance across all hosts in the pool (healthy and unhealthy). The threshold can be disabled by setting it to 0%. The default is 0% as it's not typically applicable in k8s environments with few pods per service. |  |  |
| `outlierDetectionHttpErrorCodes` _integer array_ | Specifies the HTTP response status codes that are treated as outlier detection errors. If specified, only responses with one of these status codes will be treated as errors by outlier detection. If not specified, only 5xx responses are treated as errors.  Note: Host ejection is still driven by the `consecutive5xxErrors` and `consecutiveGatewayErrors` thresholds; this field only redefines which HTTP status codes are counted as errors toward those thresholds.  Values must be in the range [100, 599]. |  |  |
| `failurePercentageThreshold` _integer_ | The failure percentage to use when determining failure percentage-based outlier detection. If the failure percentage of a given host is greater than or equal to this value, it will be ejected. Defaults to 85.  Unlike `consecutive5xxErrors` and `consecutiveGatewayErrors`, this does not require failures to occur back-to-back, so it will still eject a host whose failure rate is high but whose errors are interspersed with successful requests. |  | Maximum: 100  Minimum: 0   |


#### PeerCaCrlConfig







_Appears in:_
- [ZTunnelConfig](#ztunnelconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | When enabled, ztunnel will check certificates against the CRL |  |  |


#### PilotConfig



Configuration for Pilot.



_Appears in:_
- [Values](#values)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Controls whether Pilot is enabled. |  |  |
| `autoscaleEnabled` _boolean_ | Controls whether a HorizontalPodAutoscaler is installed for Pilot. |  |  |
| `autoscaleMin` _integer_ | Minimum number of replicas in the HorizontalPodAutoscaler for Pilot. |  |  |
| `autoscaleMax` _integer_ | Maximum number of replicas in the HorizontalPodAutoscaler for Pilot. |  |  |
| `autoscaleBehavior` _[HorizontalPodAutoscalerBehavior](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#horizontalpodautoscalerbehavior-v2-autoscaling)_ | See https://kubernetes.io/docs/tasks/run-application/horizontal-pod-autoscale/#configurable-scaling-behavior |  |  |
| `replicaCount` _integer_ | Number of replicas in the Pilot Deployment.  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `image` _string_ | Image name used for Pilot.  This can be set either to image name if hub is also set, or can be set to the full hub:name string.  Examples: custom-pilot, docker.io/someuser:custom-pilot |  |  |
| `traceSampling` _float_ | Trace sampling fraction.  Used to set the fraction of time that traces are sampled. Higher values are more accurate but add CPU overhead.  Allowed values: 0.0 to 1.0 |  |  |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#resourcerequirements-v1-core)_ | K8s resources settings.  See https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/#resource-requests-and-limits-of-pod-and-container  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `cpu` _[TargetUtilizationConfig](#targetutilizationconfig)_ | Target CPU utilization used in HorizontalPodAutoscaler.  See https://kubernetes.io/docs/tasks/run-application/horizontal-pod-autoscale/  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `nodeSelector` _object (keys:string, values:string)_ | K8s node selector.  See https://kubernetes.io/docs/concepts/configuration/assign-pod-node/#nodeselector  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `keepaliveMaxServerConnectionAge` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | Maximum duration that a sidecar can be connected to a pilot.  This setting balances out load across pilot instances, but adds some resource overhead.  Examples: 300s, 30m, 1h |  |  |
| `deploymentLabels` _object (keys:string, values:string)_ | Labels that are added to Pilot deployment.  See https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/ |  |  |
| `podLabels` _object (keys:string, values:string)_ | Labels that are added to Pilot pods.  See https://kubernetes.io/docs/concepts/overview/working-with-objects/labels/ |  |  |
| `configMap` _boolean_ | Configuration settings passed to Pilot as a ConfigMap.  This controls whether the mesh config map, generated from values.yaml is generated. If false, pilot wil use default values or user-supplied values, in that order of preference. |  |  |
| `env` _object (keys:string, values:string)_ | Environment variables passed to the Pilot container.  Examples: env:   ENV_VAR_1: value1   ENV_VAR_2: value2 |  |  |
| `affinity` _[Affinity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#affinity-v1-core)_ | K8s affinity to set on the Pilot Pods. |  |  |
| `rollingMaxSurge` _[IntOrString](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#intorstring-intstr-util)_ | K8s rolling update strategy  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  | XIntOrString: \{\}   |
| `rollingMaxUnavailable` _[IntOrString](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#intorstring-intstr-util)_ | The number of pods that can be unavailable during a rolling update (see `strategy.rollingUpdate.maxUnavailable` here: https://kubernetes.io/docs/reference/kubernetes-api/workload-resources/deployment-v1/#DeploymentSpec). May be specified as a number of pods or as a percent of the total number of pods at the start of the update.  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  | XIntOrString: \{\}   |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#toleration-v1-core) array_ | The node tolerations to be applied to the Pilot deployment so that it can be scheduled to particular nodes with matching taints. More info: https://kubernetes.io/docs/reference/kubernetes-api/workload-resources/pod-v1/#scheduling  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `podAnnotations` _object (keys:string, values:string)_ | K8s annotations for pods.  See: https://kubernetes.io/docs/concepts/overview/working-with-objects/annotations/  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `serviceAnnotations` _object (keys:string, values:string)_ | K8s annotations for the Service.  See: https://kubernetes.io/docs/concepts/overview/working-with-objects/annotations/ |  |  |
| `serviceAccountAnnotations` _object (keys:string, values:string)_ | K8s annotations for the service account |  |  |
| `jwksResolverExtraRootCA` _string_ | Specifies an extra root certificate in PEM format. This certificate will be trusted by pilot when resolving JWKS URIs. |  |  |
| `hub` _string_ | Hub to pull the container image from. Image will be `Hub/Image:Tag-Variant`. |  |  |
| `tag` _string_ | The container image tag to pull. Image will be `Hub/Image:Tag-Variant`. |  |  |
| `variant` _string_ | The container image variant to pull. Options are "debug" or "distroless". Unset will use the default for the given version. |  |  |
| `seccompProfile` _[SeccompProfile](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#seccompprofile-v1-core)_ | The seccompProfile for the Pilot container.  See: https://kubernetes.io/docs/tutorials/security/seccomp/ |  |  |
| `topologySpreadConstraints` _[TopologySpreadConstraint](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#topologyspreadconstraint-v1-core) array_ | The k8s topologySpreadConstraints for the Pilot pods. |  |  |
| `terminationGracePeriodSeconds` _integer_ | The k8s terminationGracePeriodSeconds for the Pilot pods. |  |  |
| `extraContainerArgs` _string array_ | Additional container arguments for the Pilot container. |  |  |
| `volumeMounts` _[VolumeMount](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#volumemount-v1-core) array_ | Additional volumeMounts to add to the Pilot container. |  |  |
| `volumes` _[Volume](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#volume-v1-core) array_ | Additional volumes to add to the Pilot Pod. |  |  |
| `ipFamilies` _string array_ | Defines which IP family to use for single stack or the order of IP families for dual-stack. Valid list items are "IPv4", "IPv6". More info: https://kubernetes.io/docs/concepts/services-networking/dual-stack/#services |  |  |
| `ipFamilyPolicy` _string_ | Controls whether Services are configured to use IPv4, IPv6, or both. Valid options are PreferDualStack, RequireDualStack, and SingleStack. More info: https://kubernetes.io/docs/concepts/services-networking/dual-stack/#services |  |  |
| `memory` _[TargetUtilizationConfig](#targetutilizationconfig)_ | Target memory utilization used in HorizontalPodAutoscaler.  See https://kubernetes.io/docs/tasks/run-application/horizontal-pod-autoscale/  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `cni` _[CNIUsageConfig](#cniusageconfig)_ | Configures whether to use an existing CNI installation for workloads |  |  |
| `taint` _[PilotTaintControllerConfig](#pilottaintcontrollerconfig)_ |  |  |  |
| `trustedZtunnelNamespace` _string_ | If set, `istiod` will allow connections from trusted node proxy ztunnels in the provided namespace. |  |  |
| `istiodRemote` _[IstiodRemoteConfig](#istiodremoteconfig)_ | Configuration for the istio-discovery chart when istiod is running in a remote cluster (e.g. "remote control plane"). |  |  |
| `envVarFrom` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#envvar-v1-core) array_ | Configuration for the istio-discovery chart |  |  |
| `crlConfigMapName` _string_ | Select a custom name for istiod's plugged-in CA CRL ConfigMap. |  |  |
| `initContainers` _[Container](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#container-v1-core) array_ | Init containers for the istiod pod. |  |  |
| `pdb` _[PodDisruptionBudgetConfig](#poddisruptionbudgetconfig)_ | Pod disruption budget for istiod. See https://kubernetes.io/docs/concepts/workloads/pods/disruptions/ |  |  |
| `deploymentAnnotations` _object (keys:string, values:string)_ | Annotations for the istiod deployment. |  |  |
| `sidecarInjectorWebhookAnnotations` _object (keys:string, values:string)_ | Annotations for the sidecar injector webhook. |  |  |
| `trustedZtunnelName` _string_ | The name of the ztunnel that istiod should trust for mTLS. |  |  |
| `minReadySeconds` _integer_ | Minimum number of seconds a newly created Pilot pod must be ready, without any of its containers crashing, for it to be considered available (see `minReadySeconds` here: https://kubernetes.io/docs/reference/kubernetes-api/workload-resources/deployment-v1/#DeploymentSpec). Defaults to 0 (the pod is considered available as soon as it is ready). |  |  |
| `trafficDistribution` _string_ | Traffic distribution preference for the istiod service. See https://kubernetes.io/docs/reference/networking/virtual-ips/#traffic-distribution |  |  |
| `terminationMessagePolicy` _string_ | The terminationMessagePolicy of the discovery container. |  |  |
| `resourceGroup` _[ResourceGroup](#resourcegroup)_ | Selects which resources this release renders, so one istiod revision can be installed as one `shared` release plus several `workload` releases, for example one per zone. |  | Enum: [default shared workload]   |




#### PilotTaintControllerConfig







_Appears in:_
- [PilotConfig](#pilotconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enable the untaint controller for new nodes. This aims to solve a race for CNI installation on new nodes. For this to work, the newly added nodes need to have the istio CNI taint as they are added to the cluster. This is usually done by configuring the cluster infra provider. |  |  |
| `namespace` _string_ | The namespace of the CNI daemonset, incase it's not the same as istiod. |  |  |
| `name` _string_ | The taint key used by the node-untaint controller to identify nodes that should be untainted. This corresponds to the Helm chart value `values.pilot.taint.name` and the environment variable `PILOT_NODE_UNTAINT_CONTROLLERS_TAINT_NAME` used by istiod. |  |  |


#### PodDisruptionBudgetConfig



Configuration for the istiod PodDisruptionBudget.



_Appears in:_
- [PilotConfig](#pilotconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `minAvailable` _[IntOrString](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#intorstring-intstr-util)_ | Minimum available pods (integer or percentage string). Ignored if maxUnavailable is set. |  | XIntOrString: \{\}   |
| `maxUnavailable` _[IntOrString](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#intorstring-intstr-util)_ | Maximum unavailable pods (integer or percentage string). Takes precedence over minAvailable. |  | XIntOrString: \{\}   |
| `unhealthyPodEvictionPolicy` _string_ | Eviction policy for unhealthy pods guarded by the PodDisruptionBudget. See https://kubernetes.io/blog/2023/01/06/unhealthy-pod-eviction-policy-for-pdbs/ |  |  |
| `labels` _object (keys:string, values:string)_ | Additional labels for the istiod PodDisruptionBudget. |  |  |








#### PrivateKeyProvider



PrivateKeyProvider defines private key configuration for gateways and sidecars. This can be configured
mesh-wide or individual per-workload basis.



_Appears in:_
- [MeshConfigProxyConfig](#meshconfigproxyconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cryptomb` _[PrivateKeyProviderCryptoMb](#privatekeyprovidercryptomb)_ | Use CryptoMb private key provider |  |  |
| `qat` _[PrivateKeyProviderQAT](#privatekeyproviderqat)_ | Use QAT private key provider |  |  |


#### PrivateKeyProviderCryptoMb

_Underlying type:_ _[struct{PollDelay *k8s.io/apimachinery/pkg/apis/meta/v1.Duration "json:\"pollDelay,omitempty\""; Fallback *bool "json:\"fallback,omitempty\""}](#struct{polldelay-*k8sioapimachinerypkgapismetav1duration-"json:\"polldelay,omitempty\"";-fallback-*bool-"json:\"fallback,omitempty\""})_

CryptoMb PrivateKeyProvider configuration



_Appears in:_
- [PrivateKeyProvider](#privatekeyprovider)



#### PrivateKeyProviderQAT

_Underlying type:_ _[struct{PollDelay *k8s.io/apimachinery/pkg/apis/meta/v1.Duration "json:\"pollDelay,omitempty\""; Fallback *bool "json:\"fallback,omitempty\""}](#struct{polldelay-*k8sioapimachinerypkgapismetav1duration-"json:\"polldelay,omitempty\"";-fallback-*bool-"json:\"fallback,omitempty\""})_

QAT (QuickAssist Technology) PrivateKeyProvider configuration



_Appears in:_
- [PrivateKeyProvider](#privatekeyprovider)



#### ProxyConfig



Configuration for Proxy.



_Appears in:_
- [GlobalConfig](#globalconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `autoInject` _string_ | Controls the 'policy' in the sidecar injector. |  |  |
| `clusterDomain` _string_ | Domain for the cluster, default: "cluster.local".  K8s allows this to be customized, see https://kubernetes.io/docs/tasks/administer-cluster/dns-custom-nameservers/ |  |  |
| `componentLogLevel` _string_ | Per Component log level for proxy, applies to gateways and sidecars.  If a component level is not set, then the global "logLevel" will be used. If left empty, "misc:error" is used. |  |  |
| `enableCoreDump` _boolean_ | Enables core dumps for newly injected sidecars.  If set, newly injected sidecars will have core dumps enabled.  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `excludeInboundPorts` _string_ | Specifies the Istio ingress ports not to capture. |  |  |
| `excludeIPRanges` _string_ | Lists the excluded IP ranges of Istio egress traffic that the sidecar captures. |  |  |
| `image` _string_ | Image name or path for the proxy, default: "proxyv2".  If registry or tag are not specified, global.hub and global.tag are used.  Examples: my-proxy (uses global.hub/tag), docker.io/myrepo/my-proxy:v1.0.0 |  |  |
| `includeIPRanges` _string_ | Lists the IP ranges of Istio egress traffic that the sidecar captures.  Example: "172.30.0.0/16,172.20.0.0/16" This would only capture egress traffic on those two IP Ranges, all other outbound traffic would # be allowed by the sidecar." |  |  |
| `logLevel` _string_ | Log level for proxy, applies to gateways and sidecars. If left empty, "warning" is used. Expected values are: trace\\|debug\\|info\\|warning\\|error\\|critical\\|off |  |  |
| `outlierLogPath` _string_ | Path to the file to which the proxy will write outlier detection logs.  Example: "/dev/stdout" This would write the logs to standard output. |  |  |
| `privileged` _boolean_ | Enables privileged securityContext for the istio-proxy container.  See https://kubernetes.io/docs/tasks/configure-pod-container/security-context/ |  |  |
| `readinessInitialDelaySeconds` _integer_ | Sets the initial delay for readiness probes in seconds. |  |  |
| `readinessPeriodSeconds` _integer_ | Sets the interval between readiness probes in seconds. |  |  |
| `readinessFailureThreshold` _integer_ | Sets the number of successive failed probes before indicating readiness failure. |  |  |
| `readinessTimeoutSeconds` _integer_ | Sets the timeout for readiness probes in seconds. |  |  |
| `seccompProfile` _[SeccompProfile](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#seccompprofile-v1-core)_ | Configures the seccomp profile for the istio-validation and istio-proxy containers.  See: https://kubernetes.io/docs/tutorials/security/seccomp/ |  |  |
| `startupProbe` _[StartupProbe](#startupprobe)_ | Configures the startup probe for the istio-proxy container. |  |  |
| `statusPort` _integer_ | Default port used for the Pilot agent's health checks. |  |  |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#resourcerequirements-v1-core)_ | K8s resources settings.  See https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/#resource-requests-and-limits-of-pod-and-container  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `tracer` _[Tracer](#tracer)_ | Specify which tracer to use. One of: zipkin, lightstep, datadog, stackdriver. If using stackdriver tracer outside GCP, set env GOOGLE_APPLICATION_CREDENTIALS to the GCP credential file. |  | Enum: [zipkin lightstep datadog stackdriver openCensusAgent none]   |
| `excludeOutboundPorts` _string_ | A comma separated list of outbound ports to be excluded from redirection to Envoy. |  |  |
| `lifecycle` _[Lifecycle](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#lifecycle-v1-core)_ | The k8s lifecycle hooks definition (pod.spec.containers.lifecycle) for the proxy container. More info: https://kubernetes.io/docs/concepts/containers/container-lifecycle-hooks/#container-hooks |  |  |
| `holdApplicationUntilProxyStarts` _boolean_ | Controls if sidecar is injected at the front of the container list and blocks the start of the other containers until the proxy is ready  Deprecated: replaced by ProxyConfig setting which allows per-pod configuration of this behavior.  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `includeInboundPorts` _string_ | A comma separated list of inbound ports for which traffic is to be redirected to Envoy. The wildcard character '*' can be used to configure redirection for all ports. |  |  |
| `includeOutboundPorts` _string_ | A comma separated list of outbound ports for which traffic is to be redirected to Envoy, regardless of the destination IP. |  |  |
| `variant` _string_ | The variant of the proxy container image to use. Options are "debug" or "distroless". Unset will use global.variant. |  |  |


#### ProxyConfigConnectionSettings



Settings that control proxy connection handling, buffering, timeouts,
HTTP/2 tuning, header/path normalization, and connection limits.


The `profile` field selects a set of recommended defaults for these settings.
Any field explicitly set always takes precedence over profile defaults.


These settings primarily configure the downstream side of the proxy —
listeners and the HTTP Connection Manager. The exception is
`cluster_per_connection_buffer_limit_bytes`, which applies at the
cluster level.


Where DestinationRule configures behavior at the upstream cluster level
(notably `connectionPoolSettings.tcp.idleTimeout`), both apply
independently at different hops rather than one overriding the other:
DestinationRule governs Envoy → upstream connections, while these
settings govern downstream → Envoy connections. For per-destination
connection pool configuration, use DestinationRule's
`connectionPoolSettings`.



_Appears in:_
- [MeshConfigProxyConfig](#meshconfigproxyconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `profile` _[ProxyConfigConnectionSettingsProfile](#proxyconfigconnectionsettingsprofile)_ | The config profile to use. Determines default values for all fields in this message. |  | Enum: [SIDECAR EDGE]   |
| `listenerPerConnectionBufferLimitBytes` _integer_ | Soft limit on size of the listener's new connection read and write buffers in bytes. See Envoy's [per_connection_buffer_limit_bytes](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/listener/v3/listener.proto#envoy-v3-api-field-config-listener-v3-listener-per-connection-buffer-limit-bytes). |  |  |
| `clusterPerConnectionBufferLimitBytes` _integer_ | Soft limit on size of the cluster's new connection read and write buffers in bytes. See Envoy's [per_connection_buffer_limit_bytes](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/cluster/v3/cluster.proto#envoy-v3-api-field-config-cluster-v3-cluster-per-connection-buffer-limit-bytes). |  |  |
| `httpIdleTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | The idle timeout for HTTP connections. The idle timeout is defined as the period in which there are no active requests. When the idle timeout is reached, the connection will be closed. Note that request-based timeouts mean that HTTP/2 PINGs will not keep the connection alive. See Envoy's [idle_timeout](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/core/v3/protocol.proto#envoy-v3-api-field-config-core-v3-httpprotocoloptions-idle-timeout). |  |  |
| `httpMaxConnectionDuration` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | The maximum duration of a connection. When this duration is reached, a drain sequence will begin and the connection will be closed after the drain timeout period if there are no active streams. See Envoy's [max_connection_duration](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/core/v3/protocol.proto#envoy-v3-api-field-config-core-v3-httpprotocoloptions-max-connection-duration). |  |  |
| `httpDrainTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | The time that Envoy will wait between sending an HTTP/2 shutdown notification (GOAWAY frame with max stream ID) and a final GOAWAY frame. This is used so that Envoy can drain in-flight requests. See Envoy's [drain_timeout](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/filters/network/http_connection_manager/v3/http_connection_manager.proto#envoy-v3-api-field-extensions-filters-network-http-connection-manager-v3-httpconnectionmanager-drain-timeout). |  |  |
| `httpRequestTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | The amount of time that Envoy will wait for the entire request to be received. The timer is activated when the request is initiated, and is disarmed when the last byte of the request is sent upstream or when the response is initiated. See Envoy's [request_timeout](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/filters/network/http_connection_manager/v3/http_connection_manager.proto#envoy-v3-api-field-extensions-filters-network-http-connection-manager-v3-httpconnectionmanager-request-timeout). |  |  |
| `httpRequestHeadersTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | The amount of time Envoy will wait for the request headers to be received. The timer is activated when the first byte of the headers is received and is disarmed when the last byte of the headers has been received. See Envoy's [request_headers_timeout](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/filters/network/http_connection_manager/v3/http_connection_manager.proto#envoy-v3-api-field-extensions-filters-network-http-connection-manager-v3-httpconnectionmanager-request-headers-timeout). |  |  |
| `httpStreamIdleTimeout` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | The amount of time that Envoy will allow a stream to exist with no activity. The timer is reset each time an encode/decode event for headers or data is processed for the stream. See Envoy's [stream_idle_timeout](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/filters/network/http_connection_manager/v3/http_connection_manager.proto#envoy-v3-api-field-extensions-filters-network-http-connection-manager-v3-httpconnectionmanager-stream-idle-timeout). |  |  |
| `httpMaxStreamDuration` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#duration-v1-meta)_ | Total duration to keep alive an HTTP request/response stream. If the time limit is reached, the stream will be reset independent of any other timeouts. See Envoy's [max_stream_duration](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/core/v3/protocol.proto#envoy-v3-api-field-config-core-v3-httpprotocoloptions-max-stream-duration). |  |  |
| `httpMaxConcurrentStreams` _integer_ | Maximum number of concurrent streams allowed for HTTP/2 connections. See Envoy's [max_concurrent_streams](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/core/v3/protocol.proto#envoy-v3-api-field-config-core-v3-http2protocoloptions-max-concurrent-streams). |  |  |
| `http2InitialStreamWindowSize` _integer_ | Initial stream-level flow-control window size for HTTP/2 connections. Valid values range from 65535 (2^16 - 1, HTTP/2 default) to 2147483647 (2^31 - 1, HTTP/2 maximum). See Envoy's [initial_stream_window_size](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/core/v3/protocol.proto#envoy-v3-api-field-config-core-v3-http2protocoloptions-initial-stream-window-size). |  |  |
| `http2InitialConnectionWindowSize` _integer_ | Initial connection-level flow-control window size for HTTP/2 connections. Valid values range from 65535 (2^16 - 1, HTTP/2 default) to 2147483647 (2^31 - 1, HTTP/2 maximum). See Envoy's [initial_connection_window_size](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/core/v3/protocol.proto#envoy-v3-api-field-config-core-v3-http2protocoloptions-initial-connection-window-size). |  |  |
| `httpHeadersWithUnderscoresAction` _[ProxyConfigConnectionSettingsHeadersWithUnderscoresAction](#proxyconfigconnectionsettingsheaderswithunderscoresaction)_ | Action to take when a client request contains header names with underscore characters. See Envoy's [headers_with_underscores_action](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/core/v3/protocol.proto#envoy-v3-api-field-config-core-v3-httpprotocoloptions-headers-with-underscores-action). |  | Enum: [HEADERS_WITH_UNDERSCORES_UNSPECIFIED HEADERS_WITH_UNDERSCORES_ALLOW HEADERS_WITH_UNDERSCORES_REJECT_REQUEST HEADERS_WITH_UNDERSCORES_DROP_HEADER]   |
| `httpMergeSlashes` _boolean_ | Determines if adjacent slashes in the path are merged into a single slash. This is useful for protecting against path confusion attacks where different backend services interpret paths with multiple slashes differently. See Envoy's [merge_slashes](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/filters/network/http_connection_manager/v3/http_connection_manager.proto#envoy-v3-api-field-extensions-filters-network-http-connection-manager-v3-httpconnectionmanager-merge-slashes). |  |  |
| `httpPathWithEscapedSlashesAction` _[ProxyConfigConnectionSettingsPathWithEscapedSlashesAction](#proxyconfigconnectionsettingspathwithescapedslashesaction)_ | Action to take when a request path contains escaped slash sequences (%2F, %5C). See Envoy's [path_with_escaped_slashes_action](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/filters/network/http_connection_manager/v3/http_connection_manager.proto#envoy-v3-api-field-extensions-filters-network-http-connection-manager-v3-httpconnectionmanager-path-with-escaped-slashes-action). |  | Enum: [PATH_WITH_ESCAPED_SLASHES_UNSPECIFIED KEEP_UNCHANGED REJECT_REQUEST UNESCAPE_AND_REDIRECT UNESCAPE_AND_FORWARD]   |
| `listenerConnectionLimit` _integer_ | The maximum number of connections that a single listener will accept. Maps to Envoy's per-listener connection limit via runtime configuration (`envoy.resource_limits.listener.<listener_name>.connection_limit`). See Envoy's [edge best practices](https://www.envoyproxy.io/docs/envoy/latest/configuration/best_practices/edge). |  |  |
| `globalDownstreamConnectionLimit` _integer_ | The maximum number of downstream connections allowed across all listeners. Maps to Envoy's global downstream max connections via runtime configuration (`overload.global_downstream_max_connections`). See Envoy's [edge best practices](https://www.envoyproxy.io/docs/envoy/latest/configuration/best_practices/edge). |  |  |


#### ProxyConfigConnectionSettingsHeadersWithUnderscoresAction

_Underlying type:_ _string_

Action to take when Envoy receives client request with header names containing underscore characters.

_Validation:_
- Enum: [HEADERS_WITH_UNDERSCORES_UNSPECIFIED HEADERS_WITH_UNDERSCORES_ALLOW HEADERS_WITH_UNDERSCORES_REJECT_REQUEST HEADERS_WITH_UNDERSCORES_DROP_HEADER]

_Appears in:_
- [ProxyConfigConnectionSettings](#proxyconfigconnectionsettings)

| Field | Description |
| --- | --- |
| `HEADERS_WITH_UNDERSCORES_UNSPECIFIED` | Unspecified. When profile is EDGE, defaults to HEADERS_WITH_UNDERSCORES_REJECT_REQUEST. Otherwise defaults to HEADERS_WITH_UNDERSCORES_ALLOW.  |
| `HEADERS_WITH_UNDERSCORES_ALLOW` | Allow headers with underscores.  |
| `HEADERS_WITH_UNDERSCORES_REJECT_REQUEST` | Reject client request with 400 status. HTTP/1 requests are rejected with the "underscore_in_headers" response code.  |
| `HEADERS_WITH_UNDERSCORES_DROP_HEADER` | Drop the header with name containing underscores. The header is dropped before the filter chain is invoked and as such filters will not see the header.  |


#### ProxyConfigConnectionSettingsPathWithEscapedSlashesAction

_Underlying type:_ _string_

Determines the action for request paths that contain escaped slashes (%2F, %2f, %5C, %5c).

_Validation:_
- Enum: [PATH_WITH_ESCAPED_SLASHES_UNSPECIFIED KEEP_UNCHANGED REJECT_REQUEST UNESCAPE_AND_REDIRECT UNESCAPE_AND_FORWARD]

_Appears in:_
- [ProxyConfigConnectionSettings](#proxyconfigconnectionsettings)

| Field | Description |
| --- | --- |
| `PATH_WITH_ESCAPED_SLASHES_UNSPECIFIED` | Unspecified. When profile is EDGE, defaults to UNESCAPE_AND_REDIRECT. Otherwise defaults to KEEP_UNCHANGED.  |
| `KEEP_UNCHANGED` | Keep escaped slashes as they are.  |
| `REJECT_REQUEST` | Reject client request with 400 status.  |
| `UNESCAPE_AND_REDIRECT` | Unescape %2F and %5C sequences and redirect the request to the new path if the result path is different.  |
| `UNESCAPE_AND_FORWARD` | Unescape %2F and %5C sequences and forward the request. Note that this option may introduce path confusion vulnerabilities if the backend service does not expect unescaped slashes.  |


#### ProxyConfigConnectionSettingsProfile

_Underlying type:_ _string_

Profile selects a default value set for the fields in this message.
Explicitly setting any field always takes precedence over profile defaults.

_Validation:_
- Enum: [SIDECAR EDGE]

_Appears in:_
- [ProxyConfigConnectionSettings](#proxyconfigconnectionsettings)

| Field | Description |
| --- | --- |
| `SIDECAR` | SIDECAR profile preserves existing Istio behavior. This is the default profile. No additional defaults are applied.  |
| `EDGE` | EDGE profile applies Envoy's recommended defaults for edge gateway deployments. See https://www.envoyproxy.io/docs/envoy/latest/configuration/best_practices/edge Explicitly setting any field overrides the corresponding profile default. Defaults applied by this profile:   listener_per_connection_buffer_limit_bytes: 32768 (32 KiB)   cluster_per_connection_buffer_limit_bytes:  32768 (32 KiB)   http_idle_timeout:                          3600s (1 hour)   http_request_timeout:                       300s  (5 minutes)   http_stream_idle_timeout:                   300s  (5 minutes)   http_max_concurrent_streams:                100   http2_initial_stream_window_size:           65536 (64 KiB)   http2_initial_connection_window_size:       1048576 (1 MiB)   http_headers_with_underscores_action:       HEADERS_WITH_UNDERSCORES_REJECT_REQUEST   http_merge_slashes:                         true   http_path_with_escaped_slashes_action:      UNESCAPE_AND_REDIRECT  |


#### ProxyConfigInboundInterceptionMode

_Underlying type:_ _string_

The mode used to redirect inbound traffic to Envoy.
This setting has no effect on outbound traffic: iptables `REDIRECT` is always used for
outbound connections.

_Validation:_
- Enum: [REDIRECT TPROXY NONE]

_Appears in:_
- [MeshConfigProxyConfig](#meshconfigproxyconfig)

| Field | Description |
| --- | --- |
| `REDIRECT` | The `REDIRECT` mode uses iptables `REDIRECT` to `NAT` and redirect to Envoy. This mode loses source IP addresses during redirection. This is the default redirection mode.  |
| `TPROXY` | The `TPROXY` mode uses iptables `TPROXY` to redirect to Envoy. This mode preserves both the source and destination IP addresses and ports, so that they can be used for advanced filtering and manipulation. This mode also configures the sidecar to run with the `CAP_NET_ADMIN` capability, which is required to use `TPROXY`.  |
| `NONE` | The `NONE` mode does not configure redirect to Envoy at all. This is an advanced configuration that typically requires changes to user applications.  |


#### ProxyConfigProxyHeaders







_Appears in:_
- [MeshConfigProxyConfig](#meshconfigproxyconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `forwardedClientCert` _[ForwardClientCertDetails](#forwardclientcertdetails)_ | Controls the `X-Forwarded-Client-Cert` header for inbound sidecar requests. To set this on gateways, use the `Topology` setting. To disable the header, configure either `SANITIZE` (to always remove the header, if present) or `FORWARD_ONLY` (to leave the header as-is). By default, `APPEND_FORWARD` will be used. |  | Enum: [UNDEFINED SANITIZE FORWARD_ONLY APPEND_FORWARD SANITIZE_SET ALWAYS_FORWARD_ONLY]   |
| `setCurrentClientCertDetails` _[ProxyConfigProxyHeadersSetCurrentClientCertDetails](#proxyconfigproxyheaderssetcurrentclientcertdetails)_ | This field is valid only when forward_client_cert_details is APPEND_FORWARD or SANITIZE_SET and the client connection is mTLS. It specifies the fields in the client certificate to be forwarded. Note that `Hash` is always set, and `By` is always set when the client certificate presents the URI type Subject Alternative Name value. |  |  |
| `requestId` _[ProxyConfigProxyHeadersRequestId](#proxyconfigproxyheadersrequestid)_ | Controls the `X-Request-Id` header. If enabled, a request ID is generated for each request if one is not already set. This applies to all types of traffic (inbound, outbound, and gateways). If disabled, no request ID will be generate for the request. If it is already present, it will be preserved. Warning: request IDs are a critical component to mesh tracing and logging, so disabling this is not recommended. This header is enabled by default if not configured. |  |  |
| `server` _[ProxyConfigProxyHeadersServer](#proxyconfigproxyheadersserver)_ | Controls the `server` header. If enabled, the `Server: istio-envoy` header is set in response headers for inbound traffic (including gateways). If disabled, the `Server` header is not modified. If it is already present, it will be preserved. |  |  |
| `attemptCount` _[ProxyConfigProxyHeadersAttemptCount](#proxyconfigproxyheadersattemptcount)_ | Controls the `X-Envoy-Attempt-Count` header. If enabled, this header will be added on outbound request headers (including gateways) that have retries configured. If disabled, this header will not be set. If it is already present, it will be preserved. This header is enabled by default if not configured. |  |  |
| `envoyDebugHeaders` _[ProxyConfigProxyHeadersEnvoyDebugHeaders](#proxyconfigproxyheadersenvoydebugheaders)_ | Controls various `X-Envoy-*` headers, such as `X-Envoy-Overloaded` and `X-Envoy-Upstream-Service-Time`. If enabled, these headers will be included. If disabled, these headers will not be set. If they are already present, they will be preserved. See the [Envoy documentation](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/filters/http/router/v3/router.proto#envoy-v3-api-field-extensions-filters-http-router-v3-router-suppress-envoy-headers) for more details. These headers are enabled by default if not configured. |  |  |
| `metadataExchangeHeaders` _[ProxyConfigProxyHeadersMetadataExchangeHeaders](#proxyconfigproxyheadersmetadataexchangeheaders)_ | Controls Istio metadata exchange headers `X-Envoy-Peer-Metadata` and `X-Envoy-Peer-Metadata-Id`. By default, the behavior is unspecified. If IN_MESH, these headers will not be appended to outbound requests from sidecars to services not in-mesh. |  |  |
| `preserveHttp1HeaderCase` _boolean_ | When true, the original case of HTTP/1.x headers will be preserved as they pass through the proxy, rather than normalizing them to lowercase. This field is particularly useful for applications that require case-sensitive headers for interoperability with downstream systems or APIs that expect specific casing. The preserve_http1_header_case option only applies to HTTP/1.x traffic, as HTTP/2 requires all headers to be lowercase per the protocol specification. Envoy will ignore this field for HTTP/2 requests and automatically normalize headers to lowercase, ensuring compliance with HTTP/2 standards. |  |  |
| `xForwardedHost` _[ProxyConfigProxyHeadersXForwardedHost](#proxyconfigproxyheadersxforwardedhost)_ | Controls the `X-Forwarded-Host` header. If enabled, the `X-Forwarded-Host` header is appended with the original host when it is rewritten. This header is disabled by default. |  |  |
| `xForwardedPort` _[ProxyConfigProxyHeadersXForwardedPort](#proxyconfigproxyheadersxforwardedport)_ | Controls the `X-Forwarded-Port` header. If enabled, the `X-Forwarded-Port` header is header with the port value client used to connect to Envoy. It will be ignored if the ``x-forwarded-port`` header has been set by any trusted proxy in front of Envoy. This header is disabled by default. |  |  |


#### ProxyConfigProxyHeadersAttemptCount

_Underlying type:_ _[struct{Disabled *bool "json:\"disabled,omitempty\""}](#struct{disabled-*bool-"json:\"disabled,omitempty\""})_





_Appears in:_
- [ProxyConfigProxyHeaders](#proxyconfigproxyheaders)



#### ProxyConfigProxyHeadersEnvoyDebugHeaders

_Underlying type:_ _[struct{Disabled *bool "json:\"disabled,omitempty\""}](#struct{disabled-*bool-"json:\"disabled,omitempty\""})_





_Appears in:_
- [ProxyConfigProxyHeaders](#proxyconfigproxyheaders)



#### ProxyConfigProxyHeadersMetadataExchangeHeaders

_Underlying type:_ _[struct{Mode ProxyConfigProxyHeadersMetadataExchangeMode "json:\"mode,omitempty\""}](#struct{mode-proxyconfigproxyheadersmetadataexchangemode-"json:\"mode,omitempty\""})_





_Appears in:_
- [ProxyConfigProxyHeaders](#proxyconfigproxyheaders)





#### ProxyConfigProxyHeadersRequestId

_Underlying type:_ _[struct{Disabled *bool "json:\"disabled,omitempty\""}](#struct{disabled-*bool-"json:\"disabled,omitempty\""})_





_Appears in:_
- [ProxyConfigProxyHeaders](#proxyconfigproxyheaders)



#### ProxyConfigProxyHeadersServer

_Underlying type:_ _[struct{Disabled *bool "json:\"disabled,omitempty\""; Value *string "json:\"value,omitempty\""}](#struct{disabled-*bool-"json:\"disabled,omitempty\"";-value-*string-"json:\"value,omitempty\""})_





_Appears in:_
- [ProxyConfigProxyHeaders](#proxyconfigproxyheaders)



#### ProxyConfigProxyHeadersSetCurrentClientCertDetails

_Underlying type:_ _[struct{Subject *bool "json:\"subject,omitempty\""; Cert *bool "json:\"cert,omitempty\""; Chain *bool "json:\"chain,omitempty\""; Dns *bool "json:\"dns,omitempty\""; Uri *bool "json:\"uri,omitempty\""}](#struct{subject-*bool-"json:\"subject,omitempty\"";-cert-*bool-"json:\"cert,omitempty\"";-chain-*bool-"json:\"chain,omitempty\"";-dns-*bool-"json:\"dns,omitempty\"";-uri-*bool-"json:\"uri,omitempty\""})_





_Appears in:_
- [ProxyConfigProxyHeaders](#proxyconfigproxyheaders)



#### ProxyConfigProxyHeadersXForwardedHost

_Underlying type:_ _[struct{Enabled *bool "json:\"enabled,omitempty\""}](#struct{enabled-*bool-"json:\"enabled,omitempty\""})_





_Appears in:_
- [ProxyConfigProxyHeaders](#proxyconfigproxyheaders)



#### ProxyConfigProxyHeadersXForwardedPort

_Underlying type:_ _[struct{Enabled *bool "json:\"enabled,omitempty\""}](#struct{enabled-*bool-"json:\"enabled,omitempty\""})_





_Appears in:_
- [ProxyConfigProxyHeaders](#proxyconfigproxyheaders)



#### ProxyConfigProxyStatsMatcher



Proxy stats name matchers for stats creation. Note this is in addition to
the minimum Envoy stats that Istio generates by default.



_Appears in:_
- [MeshConfigProxyConfig](#meshconfigproxyconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `inclusionPrefixes` _string array_ | Proxy stats name prefix matcher for inclusion. |  |  |
| `inclusionSuffixes` _string array_ | Proxy stats name suffix matcher for inclusion. |  |  |
| `inclusionRegexps` _string array_ | Proxy stats name regexps matcher for inclusion. |  |  |


#### ProxyConfigTracingServiceName

_Underlying type:_ _string_

Allows specification of various Istio-supported naming schemes for the
Envoy `service_cluster` value. The `service_cluster` value is primarily used
by Envoys to provide service names for tracing spans.

_Validation:_
- Enum: [APP_LABEL_AND_NAMESPACE CANONICAL_NAME_ONLY CANONICAL_NAME_AND_NAMESPACE]

_Appears in:_
- [MeshConfigProxyConfig](#meshconfigproxyconfig)

| Field | Description |
| --- | --- |
| `APP_LABEL_AND_NAMESPACE` | Default scheme. Uses the `app` label and workload namespace to construct a cluster name. If the `app` label does not exist `istio-proxy` is used.  |
| `CANONICAL_NAME_ONLY` | Uses the canonical name for a workload (*excluding namespace*).  |
| `CANONICAL_NAME_AND_NAMESPACE` | Uses the canonical name and namespace for a workload.  |


#### ProxyImage



The following values are used to construct proxy image url.
format: `${hub}/${image_name}/${tag}-${image_type}`,
example: `registry.istio.io/release/proxyv2:1.11.1` or `registry.istio.io/release/proxyv2:1.11.1-distroless`.
This information was previously part of the Values API.



_Appears in:_
- [MeshConfigProxyConfig](#meshconfigproxyconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `imageType` _string_ | The image type of the image. Istio publishes default, debug, and distroless images. Other values are allowed if those image types (example: centos) are published to the specified hub. supported values: default, debug, distroless. |  |  |


#### ProxyInitConfig



Configuration for proxy_init container which sets the pods' networking to intercept the inbound/outbound traffic.



_Appears in:_
- [GlobalConfig](#globalconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `image` _string_ | Specifies the image for the proxy_init container. |  |  |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#resourcerequirements-v1-core)_ | K8s resources settings.  See https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/#resource-requests-and-limits-of-pod-and-container  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `forceApplyIptables` _boolean_ | Bypasses iptables idempotency handling, and attempts to apply iptables rules regardless of table state, which may cause unrecoverable failures. Do not use unless you need to work around an issue of the idempotency handling. This flag will be removed in future releases. |  |  |


#### ReaderServiceAccount







_Appears in:_
- [GlobalConfig](#globalconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  |  |
| `namespace` _string_ |  |  |  |


#### RemoteService







_Appears in:_
- [MeshConfigProxyConfig](#meshconfigproxyconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `address` _string_ | Address of a remove service used for various purposes (access log receiver, metrics receiver, etc.). Can be IP address or a fully qualified DNS name. |  |  |
| `tlsSettings` _[ClientTLSSettings](#clienttlssettings)_ | Use the `tlsSettings` to specify the tls mode to use. If the remote service uses Istio mutual TLS and shares the root CA with istiod, specify the TLS mode as `ISTIO_MUTUAL`. |  |  |
| `tcpKeepalive` _[ConnectionPoolSettingsTCPSettingsTcpKeepalive](#connectionpoolsettingstcpsettingstcpkeepalive)_ | If set then set `SO_KEEPALIVE` on the socket to enable TCP Keepalives. |  |  |


#### Resource

_Underlying type:_ _string_

Resource describes the source of configuration

_Validation:_
- Enum: [SERVICE_REGISTRY]

_Appears in:_
- [ConfigSource](#configsource)

| Field | Description |
| --- | --- |
| `SERVICE_REGISTRY` | Set to only receive service entries that are generated by the platform. These auto generated service entries are combination of services and endpoints that are generated by a specific platform e.g. k8  |


#### ResourceGroup

_Underlying type:_ _string_

Selects which resources a release of the istiod or gateway chart renders.

_Validation:_
- Enum: [default shared workload]

_Appears in:_
- [PilotConfig](#pilotconfig)

| Field | Description |
| --- | --- |
| `default` | Render every resource, as a single release does.  |
| `shared` | Render everything except the Deployment and HorizontalPodAutoscaler. The Service and PodDisruptionBudget select the pods of every `workload` release of the same revision.  |
| `workload` | Render only the Deployment and HorizontalPodAutoscaler, named after the release. The Deployment selector adds `app.kubernetes.io/instance: <release>`, so each HorizontalPodAutoscaler only counts the pods of its own release.  |


#### ResourceQuotas



Configuration for the resource quotas for the CNI DaemonSet.



_Appears in:_
- [CNIConfig](#cniconfig)
- [ZTunnelConfig](#ztunnelconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Controls whether to create resource quotas or not for the CNI DaemonSet. |  |  |
| `pods` _integer_ | The hard limit on the number of pods in the namespace where the CNI DaemonSet is deployed. |  |  |


#### ResourceScope

_Underlying type:_ _string_



_Validation:_
- Enum: [undefined all cluster namespace]

_Appears in:_
- [GlobalConfig](#globalconfig)

| Field | Description |
| --- | --- |
| `undefined` |  |
| `all` |  |
| `cluster` |  |
| `namespace` |  |




#### RevisionSummary



RevisionSummary contains information on the number of IstioRevisions associated with this Istio.



_Appears in:_
- [IstioStatus](#istiostatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `total` _integer_ | Total number of IstioRevisions currently associated with this Istio. |  |  |
| `ready` _integer_ | Number of IstioRevisions that are Ready. |  |  |
| `inUse` _integer_ | Number of IstioRevisions that are currently in use. |  |  |




#### SDSConfig



Configuration for the SecretDiscoveryService instead of using K8S secrets to mount the certificates.



_Appears in:_
- [GlobalConfig](#globalconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `token` _[SDSConfigToken](#sdsconfigtoken)_ | Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |


#### SDSConfigToken







_Appears in:_
- [SDSConfig](#sdsconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `aud` _string_ |  |  |  |


#### STSConfig



Configuration for Security Token Service (STS) server.


See https://tools.ietf.org/html/draft-ietf-oauth-token-exchange-16



_Appears in:_
- [GlobalConfig](#globalconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `servicePort` _integer_ |  |  |  |




#### ServiceEntryVisibility



ServiceEntryVisibility controls the visibility of ServiceEntry resources
across the mesh, giving a mesh administrator a way to constrain ServiceEntry
visibility without relying on external (VAP/CEL/OPA) admission validation.


Policies are evaluated in order; the first policy whose rules all match sets
the ServiceEntry's visibility. If no policy matches, `defaultVisibility`
applies. When this entire message is absent from `MeshConfig`, every
ServiceEntry is visible `PUBLIC`, preserving current Istio behavior.



_Appears in:_
- [MeshConfig](#meshconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `defaultVisibility` _[ServiceEntryVisibilityVisibility](#serviceentryvisibilityvisibility)_ | The visibility used when no policy matches a ServiceEntry. If left `VISIBILITY_UNSPECIFIED`, it resolves to `PUBLIC`. |  | Enum: [VISIBILITY_UNSPECIFIED NONE NAMESPACE PUBLIC]   |
| `applyToSidecars` _boolean_ | Whether sidecars honor these visibility semantics. When false (default), only ambient proxies (ztunnel and waypoints) apply them and sidecars continue to use `exportTo`. This enables incremental adoption during an ambient migration without affecting a working sidecar environment. |  |  |
| `policies` _[ServiceEntryVisibilityPolicy](#serviceentryvisibilitypolicy) array_ | An ordered list of policies. Each policy is evaluated in turn; the first policy whose rules all match determines the ServiceEntry's visibility. |  |  |




#### ServiceEntryVisibilityPolicy



Policy assigns a visibility to ServiceEntries that match all of its rules.



_Appears in:_
- [ServiceEntryVisibility](#serviceentryvisibility)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `visibility` _[ServiceEntryVisibilityVisibility](#serviceentryvisibilityvisibility)_ | The visibility applied to a ServiceEntry when all `matchingRules` match. |  | Enum: [VISIBILITY_UNSPECIFIED NONE NAMESPACE PUBLIC]   |
| `matchingRules` _[ServiceEntryVisibilityMatchRule](#serviceentryvisibilitymatchrule) array_ | The rules to evaluate. All rules must match (AND semantics) for this policy to apply. |  |  |


#### ServiceEntryVisibilityVisibility

_Underlying type:_ _string_

Visibility defines how widely a matching ServiceEntry is visible.

_Validation:_
- Enum: [VISIBILITY_UNSPECIFIED NONE NAMESPACE PUBLIC]

_Appears in:_
- [ServiceEntryVisibility](#serviceentryvisibility)
- [ServiceEntryVisibilityPolicy](#serviceentryvisibilitypolicy)

| Field | Description |
| --- | --- |
| `VISIBILITY_UNSPECIFIED` | Default. Resolves to `PUBLIC` to preserve legacy behavior.  |
| `NONE` | Not visible anywhere: the ServiceEntry may be written, but Istio configures no dataplane for it. Useful to expressly forbid a class of ServiceEntry.  |
| `NAMESPACE` | Visible only within the namespace the ServiceEntry is defined in. Equivalent to the legacy `exportTo: "."`.  |
| `PUBLIC` | Visible to every workload the holding control plane configures. Equivalent to the legacy `exportTo: "*"`. The reach of `PUBLIC` is a control-plane-connectivity boundary, not a fixed topological one: it extends exactly as far as the control plane that holds this ServiceEntry distributes configuration. Mesh topology therefore determines how far `PUBLIC` actually reaches, and the same entry scopes differently under different topologies. For example, in a single-primary multi-cluster mesh a `PUBLIC` ServiceEntry reaches every proxy that primary configures, spanning clusters; in a multi-primary mesh it reaches only the proxies of the control plane that holds the entry and does not propagate to the other control planes.  |


#### SidecarInjectorConfig



SidecarInjectorConfig is described in istio.io documentation.



_Appears in:_
- [Values](#values)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enableNamespacesByDefault` _boolean_ | Enables sidecar auto-injection in namespaces by default. |  |  |
| `reinvocationPolicy` _string_ | Setting this to `IfNeeded` will result in the sidecar injector being run again if additional mutations occur. Default: Never |  |  |
| `revisionLabelPrecedence` _[SidecarInjectorConfigRevisionLabelPrecedence](#sidecarinjectorconfigrevisionlabelprecedence)_ | Controls whether namespace or pod istio.io/rev labels are preferred for revisioned injection. Valid values are namespace (default) and pod. |  | Enum: [namespace pod]   |
| `neverInjectSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#labelselector-v1-meta) array_ | Instructs Istio to not inject the sidecar on those pods, based on labels that are present in those pods.  Annotations in the pods have higher precedence than the label selectors. Order of evaluation: Pod Annotations → NeverInjectSelector → AlwaysInjectSelector → Default Policy. See https://istio.io/docs/setup/kubernetes/additional-setup/sidecar-injection/#more-control-adding-exceptions |  |  |
| `alwaysInjectSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#labelselector-v1-meta) array_ | See NeverInjectSelector. |  |  |
| `rewriteAppHTTPProbe` _boolean_ |  If true, webhook or istioctl injector will rewrite PodSpec for liveness health check to redirect request to sidecar. This makes liveness check work even when mTLS is enabled. |  |  |
| `injectedAnnotations` _object (keys:string, values:string)_ | injectedAnnotations are additional annotations that will be added to the pod spec after injection This is primarily to support PSP annotations. |  |  |
| `injectionURL` _string_ | Configure the injection url for sidecar injector webhook |  |  |
| `templates` _object (keys:string, values:string)_ | Templates defines a set of custom injection templates that can be used. For example, defining:  templates:   hello: \|     metadata:       labels:         hello: world  Then starting a pod with the `inject.istio.io/templates: hello` annotation, will result in the pod being injected with the hello=world labels. This is intended for advanced configuration only; most users should use the built in template |  |  |
| `defaultTemplates` _string array_ | defaultTemplates: ["sidecar", "hello"] |  |  |


#### SidecarInjectorConfigRevisionLabelPrecedence

_Underlying type:_ _string_



_Validation:_
- Enum: [namespace pod]

_Appears in:_
- [SidecarInjectorConfig](#sidecarinjectorconfig)

| Field | Description |
| --- | --- |
| `namespace` |  |
| `pod` |  |


#### StartupProbe







_Appears in:_
- [ProxyConfig](#proxyconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enables or disables a startup probe. For optimal startup times, changing this should be tied to the readiness probe values.  If the probe is enabled, it is recommended to have delay=0s,period=15s,failureThreshold=4. This ensures the pod is marked ready immediately after the startup probe passes (which has a 1s poll interval), and doesn't spam the readiness endpoint too much  If the probe is disabled, it is recommended to have delay=1s,period=2s,failureThreshold=30. This ensures the startup is reasonable fast (polling every 2s). 1s delay is used since the startup is not often ready instantly. |  |  |
| `failureThreshold` _integer_ | Minimum consecutive failures for the probe to be considered failed after having succeeded. |  |  |


#### StatusCondition



StatusCondition represents a specific observation of an object's state.



_Appears in:_
- [IstioCNIStatus](#istiocnistatus)
- [IstioRevisionStatus](#istiorevisionstatus)
- [IstioRevisionTagStatus](#istiorevisiontagstatus)
- [IstioStatus](#istiostatus)
- [MetricsIntegrationStatus](#metricsintegrationstatus)
- [ZTunnelStatus](#ztunnelstatus)
- [ZTunnelStatus](#ztunnelstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[ConditionType](#conditiontype)_ | The type of this condition. |  |  |
| `status` _[ConditionStatus](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#conditionstatus-v1-meta)_ | The status of this condition. Can be True, False or Unknown. |  |  |
| `reason` _[ConditionReason](#conditionreason)_ | Unique, single-word, CamelCase reason for the condition's last transition. |  |  |
| `message` _string_ | Human-readable message indicating details about the last transition. |  |  |
| `lastTransitionTime` _[Time](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#time-v1-meta)_ | Last time the condition transitioned from one status to another. |  |  |


#### TargetReference



TargetReference can reference either Istio or IstioRevision objects in the cluster. In the case of referencing an Istio object, the Sail Operator will automatically update the reference to the Istio object's Active Revision.



_Appears in:_
- [IstioRevisionTagSpec](#istiorevisiontagspec)
- [ZTunnelSpec](#ztunnelspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `kind` _string_ | Kind is the kind of the target resource. |  | Enum: [Istio IstioRevision]  Required: \{\}   |
| `name` _string_ | Name is the name of the target resource. |  | MaxLength: 253  MinLength: 1  Required: \{\}   |


#### TargetUtilizationConfig



Configuration for CPU or memory target utilization for HorizontalPodAutoscaler target.



_Appears in:_
- [PilotConfig](#pilotconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `targetAverageUtilization` _integer_ | K8s utilization setting for HorizontalPodAutoscaler target.  See https://kubernetes.io/docs/tasks/run-application/horizontal-pod-autoscale/ |  |  |


#### TelemetryConfig



Controls telemetry configuration



_Appears in:_
- [Values](#values)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Controls whether telemetry is exported for Pilot. |  |  |
| `v2` _[TelemetryV2Config](#telemetryv2config)_ | Configuration for Telemetry v2. |  |  |


#### TelemetryV2Config



Controls whether pilot will configure telemetry v2.



_Appears in:_
- [TelemetryConfig](#telemetryconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Controls whether pilot will configure telemetry v2. |  |  |
| `prometheus` _[TelemetryV2PrometheusConfig](#telemetryv2prometheusconfig)_ | Telemetry v2 settings for prometheus. |  |  |
| `stackdriver` _[TelemetryV2StackDriverConfig](#telemetryv2stackdriverconfig)_ | Telemetry v2 settings for stackdriver. |  |  |


#### TelemetryV2PrometheusConfig



Controls telemetry v2 prometheus settings.



_Appears in:_
- [TelemetryV2Config](#telemetryv2config)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Controls whether stats envoyfilter would be enabled or not. |  |  |


#### TelemetryV2StackDriverConfig



TelemetryV2StackDriverConfig controls telemetry v2 stackdriver settings.



_Appears in:_
- [TelemetryV2Config](#telemetryv2config)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ |  |  |  |


#### Topology



Topology describes the configuration for relative location of a proxy with
respect to intermediate trusted proxies and the client. These settings
control how the client attributes are retrieved from the incoming traffic by
the gateway proxy and propagated to the upstream services in the cluster.



_Appears in:_
- [MeshConfigProxyConfig](#meshconfigproxyconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `numTrustedProxies` _integer_ | Number of trusted proxies deployed in front of the Istio gateway proxy. When this option is set to value N greater than zero, the trusted client address is assumed to be the Nth address from the right end of the X-Forwarded-For (XFF) header from the incoming request. If the X-Forwarded-For (XFF) header is missing or has fewer than N addresses, the gateway proxy falls back to using the immediate downstream connection's source address as the trusted client address. Note that the gateway proxy will append the downstream connection's source address to the X-Forwarded-For (XFF) address and set the X-Envoy-External-Address header to the trusted client address before forwarding it to the upstream services in the cluster. The default value of numTrustedProxies is 0. See [Envoy XFF](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_conn_man/headers#config-http-conn-man-headers-x-forwarded-for) header handling for more details. |  |  |
| `forwardClientCertDetails` _[ForwardClientCertDetails](#forwardclientcertdetails)_ | Configures how the gateway proxy handles x-forwarded-client-cert (XFCC) header in the incoming request. |  | Enum: [UNDEFINED SANITIZE FORWARD_ONLY APPEND_FORWARD SANITIZE_SET ALWAYS_FORWARD_ONLY]   |
| `proxyProtocol` _[TopologyProxyProtocolConfiguration](#topologyproxyprotocolconfiguration)_ | Enables [PROXY protocol](http://www.haproxy.org/download/1.5/doc/proxy-protocol.txt) for downstream connections on a gateway. |  |  |


#### TopologyProxyProtocolConfiguration

_Underlying type:_ _[struct{}](#struct{})_

PROXY protocol configuration.



_Appears in:_
- [Topology](#topology)



#### Tracer

_Underlying type:_ _string_

Specifies which tracer to use.

_Validation:_
- Enum: [zipkin lightstep datadog stackdriver openCensusAgent none]

_Appears in:_
- [ProxyConfig](#proxyconfig)

| Field | Description |
| --- | --- |
| `zipkin` |  |
| `lightstep` |  |
| `datadog` |  |
| `stackdriver` |  |
| `openCensusAgent` |  |
| `none` |  |


#### TracerConfig



Configuration for each of the supported tracers.



_Appears in:_
- [GlobalConfig](#globalconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `datadog` _[TracerDatadogConfig](#tracerdatadogconfig)_ | Configuration for the datadog tracing service. |  |  |
| `lightstep` _[TracerLightStepConfig](#tracerlightstepconfig)_ | Configuration for the lightstep tracing service. |  |  |
| `zipkin` _[TracerZipkinConfig](#tracerzipkinconfig)_ | Configuration for the zipkin tracing service. |  |  |
| `stackdriver` _[TracerStackdriverConfig](#tracerstackdriverconfig)_ | Configuration for the stackdriver tracing service. |  |  |


#### TracerDatadogConfig



Configuration for the datadog tracing service.



_Appears in:_
- [TracerConfig](#tracerconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `address` _string_ | Address in host:port format for reporting trace data to the Datadog agent. |  |  |


#### TracerLightStepConfig



Configuration for the lightstep tracing service.



_Appears in:_
- [TracerConfig](#tracerconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `address` _string_ | Sets the lightstep satellite pool address in host:port format for reporting trace data. |  |  |
| `accessToken` _string_ | Sets the lightstep access token. |  |  |


#### TracerStackdriverConfig



Configuration for the stackdriver tracing service.



_Appears in:_
- [TracerConfig](#tracerconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `debug` _boolean_ | enables trace output to stdout. |  |  |
| `maxNumberOfAttributes` _integer_ | The global default max number of attributes per span. |  |  |
| `maxNumberOfAnnotations` _integer_ | The global default max number of annotation events per span. |  |  |
| `maxNumberOfMessageEvents` _integer_ | The global default max number of message events per span. |  |  |


#### TracerZipkinConfig



Configuration for the zipkin tracing service.



_Appears in:_
- [TracerConfig](#tracerconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `address` _string_ | Address of zipkin instance in host:port format for reporting trace data.  Example: <zipkin-collector-service>.<zipkin-collector-namespace>:941 |  |  |


#### Tracing



Tracing defines configuration for the tracing performed by Envoy instances.



_Appears in:_
- [MeshConfigProxyConfig](#meshconfigproxyconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `zipkin` _[TracingZipkin](#tracingzipkin)_ | Use a Zipkin tracer. |  |  |
| `datadog` _[TracingDatadog](#tracingdatadog)_ | Use a Datadog tracer. |  |  |
| `sampling` _float_ | The percentage of requests (0.0 - 100.0) that will be randomly selected for trace generation, if not requested by the client or not forced. Default is 1.0. |  |  |
| `tlsSettings` _[ClientTLSSettings](#clienttlssettings)_ | Use the tlsSettings to specify the tls mode to use. If the remote tracing service uses Istio mutual TLS and shares the root CA with istiod, specify the TLS mode as `ISTIO_MUTUAL`. |  |  |
| `enableIstioTags` _boolean_ | Determines whether or not trace spans generated by Envoy will include Istio specific tags. By default Istio specific tags are included in the trace spans. |  |  |




#### TracingDatadog

_Underlying type:_ _[struct{Address *string "json:\"address,omitempty\""}](#struct{address-*string-"json:\"address,omitempty\""})_

Datadog defines configuration for a Datadog tracer.



_Appears in:_
- [Tracing](#tracing)









#### TracingOpenCensusAgent

_Underlying type:_ _[struct{Address *string "json:\"address,omitempty\""; Context []TracingOpenCensusAgentTraceContext "json:\"context,omitempty\""}](#struct{address-*string-"json:\"address,omitempty\"";-context-[]tracingopencensusagenttracecontext-"json:\"context,omitempty\""})_

OpenCensusAgent defines configuration for an OpenCensus tracer writing to
an OpenCensus agent backend. See
[Envoy's OpenCensus trace configuration](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/trace/v3/opencensus.proto)
and
[OpenCensus trace config](https://github.com/census-instrumentation/opencensus-proto/blob/master/src/opencensus/proto/trace/v1/trace_config.proto)
for details.



_Appears in:_
- [Tracing](#tracing)







#### TracingStackdriver

_Underlying type:_ _[struct{Debug *bool "json:\"debug,omitempty\""; MaxNumberOfAttributes *int64 "json:\"maxNumberOfAttributes,omitempty\""; MaxNumberOfAnnotations *int64 "json:\"maxNumberOfAnnotations,omitempty\""; MaxNumberOfMessageEvents *int64 "json:\"maxNumberOfMessageEvents,omitempty\""}](#struct{debug-*bool-"json:\"debug,omitempty\"";-maxnumberofattributes-*int64-"json:\"maxnumberofattributes,omitempty\"";-maxnumberofannotations-*int64-"json:\"maxnumberofannotations,omitempty\"";-maxnumberofmessageevents-*int64-"json:\"maxnumberofmessageevents,omitempty\""})_

Stackdriver defines configuration for a Stackdriver tracer.
See [Envoy's OpenCensus trace configuration](https://www.envoyproxy.io/docs/envoy/latest/api-v3/config/trace/v3/opencensus.proto)
and
[OpenCensus trace config](https://github.com/census-instrumentation/opencensus-proto/blob/master/src/opencensus/proto/trace/v1/trace_config.proto) for details.



_Appears in:_
- [Tracing](#tracing)



#### TracingZipkin

_Underlying type:_ _[struct{Address *string "json:\"address,omitempty\""}](#struct{address-*string-"json:\"address,omitempty\""})_

Zipkin defines configuration for a Zipkin tracer.



_Appears in:_
- [Tracing](#tracing)



#### UpdateStrategyType

_Underlying type:_ _string_





_Appears in:_
- [IstioUpdateStrategy](#istioupdatestrategy)

| Field | Description |
| --- | --- |
| `InPlace` |  |
| `RevisionBased` |  |


#### Values







_Appears in:_
- [IstioRevisionSpec](#istiorevisionspec)
- [IstioSpec](#istiospec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `global` _[GlobalConfig](#globalconfig)_ | Global configuration for Istio components. |  |  |
| `pilot` _[PilotConfig](#pilotconfig)_ | Configuration for the Pilot component. |  |  |
| `telemetry` _[TelemetryConfig](#telemetryconfig)_ | Controls whether telemetry is exported for Pilot. |  |  |
| `sidecarInjectorWebhook` _[SidecarInjectorConfig](#sidecarinjectorconfig)_ | Configuration for the sidecar injector webhook. |  |  |
| `revision` _string_ | Identifies the revision this installation is associated with. |  |  |
| `meshConfig` _[MeshConfig](#meshconfig)_ | Defines runtime configuration of components, including Istiod and istio-agent behavior. See https://istio.io/docs/reference/config/istio.mesh.v1alpha1/ for all available options. TODO can this import the real mesh config API? |  |  |
| `base` _[BaseConfig](#baseconfig)_ | Configuration for the base component. |  |  |
| `istiodRemote` _[IstiodRemoteConfig](#istiodremoteconfig)_ | Configuration for istiod-remote. DEPRECATED - istiod-remote chart is removed and replaced with `istio-discovery --set values.istiodRemote.enabled=true`  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `profile` _string_ | Specifies which installation configuration profile to apply. |  |  |
| `compatibilityVersion` _string_ | Specifies the compatibility version to use. When this is set, the control plane will be configured with the same defaults as the specified version. |  |  |
| `experimental` _[RawMessage](#rawmessage)_ | Specifies experimental helm fields that could be removed or changed in the future |  | Schemaless: \{\}   |
| `gatewayClasses` _[RawMessage](#rawmessage)_ | Configuration for Gateway Classes |  | Schemaless: \{\}   |
| `platform` _string_ | Specifies the platform the charts are installed on, selecting a platform profile. See manifests/helm-profiles/platform-*.yaml for the supported platforms. |  |  |


#### WaypointConfig



Configuration for Waypoint proxies.



_Appears in:_
- [GlobalConfig](#globalconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#resourcerequirements-v1-core)_ | K8s resource settings.  See https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/#resource-requests-and-limits-of-pod-and-container |  |  |
| `affinity` _[Affinity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#affinity-v1-core)_ | K8s affinity settings for waypoint pods.  See https://kubernetes.io/docs/concepts/scheduling-eviction/assign-pod-node/#inter-pod-affinity-and-anti-affinity |  |  |
| `topologySpreadConstraints` _[TopologySpreadConstraint](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#topologyspreadconstraint-v1-core) array_ | K8s topology spread constraints settings.  See https://kubernetes.io/docs/concepts/workloads/pods/pod-topology-spread-constraints/ |  |  |
| `nodeSelector` _[NodeSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#nodeselector-v1-core)_ | K8s node labels settings.  See https://kubernetes.io/docs/user-guide/node-selection/ |  |  |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#toleration-v1-core) array_ | K8s tolerations settings.  See https://kubernetes.io/docs/concepts/configuration/taint-and-toleration/ |  |  |






#### ZTunnel (v1)



ZTunnel represents a deployment of the Istio ztunnel component.



_Appears in:_
- [ZTunnelList](#ztunnellist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `sailoperator.io/v1` | | |
| `kind` _string_ | `ZTunnel` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ZTunnelSpec](#ztunnelspec)_ |  | \{ namespace:ztunnel version:v1.32.2 \} |  |
| `status` _[ZTunnelStatus](#ztunnelstatus)_ |  |  |  |






#### ZTunnelConfig



Configuration for ztunnel.



_Appears in:_
- [ZTunnelValues](#ztunnelvalues)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hub` _string_ | Hub to pull the container image from. Image will be `Hub/Image:Tag-Variant`. |  |  |
| `tag` _string_ | The container image tag to pull. Image will be `Hub/Image:Tag-Variant`. |  |  |
| `variant` _string_ | The container image variant to pull. Options are "debug" or "distroless". Unset will use the default for the given version. |  |  |
| `image` _string_ | Image name to pull from. Image will be `Hub/Image:Tag-Variant`. If Image contains a "/", it will replace the entire `image` in the pod. |  |  |
| `network` _string_ | defines the network this cluster belong to. This name corresponds to the networks in the map of mesh networks. |  |  |
| `affinity` _[Affinity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#affinity-v1-core)_ | K8s affinity to set on the ztunnel Pods. Can be used to exclude ztunnel from being scheduled on specified nodes. |  |  |
| `trustBundleName` _string_ | trustBundleName, if set, will override the name of the trust bundle secret. If not set, will default to "root-cert". |  |  |
| `resourceName` _string_ | resourceName, if set, will override the naming of resources. If not set, will default to the release name. It is recommended to not set this; this is primarily for backwards compatibility. |  |  |
| `annotations` _object (keys:string, values:string)_ | Annotations to apply to all top level resources |  |  |
| `labels` _object (keys:string, values:string)_ | Labels to apply to all top level resources |  |  |
| `volumeMounts` _[VolumeMount](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#volumemount-v1-core) array_ | Additional volumeMounts to the ztunnel container |  |  |
| `volumes` _[Volume](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#volume-v1-core) array_ | Additional volumes to add to the ztunnel Pod. |  |  |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#toleration-v1-core) array_ | Tolerations for the ztunnel pod |  |  |
| `podAnnotations` _object (keys:string, values:string)_ | Annotations added to each pod. The default annotations are required for scraping prometheus (in most environments). |  |  |
| `podLabels` _object (keys:string, values:string)_ | Additional labels to apply on the pod level. |  |  |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#resourcerequirements-v1-core)_ | The k8s resource requests and limits for the ztunnel Pods. |  |  |
| `resourceQuotas` _[ResourceQuotas](#resourcequotas)_ | The resource quotas configuration for ztunnel |  |  |
| `peerCaCrl` _[PeerCaCrlConfig](#peercacrlconfig)_ | Certificate Revocation List (CRL) support for plugged-in CAs. When enabled, ztunnel will check certificates against the CRL |  |  |
| `nodeSelector` _object (keys:string, values:string)_ | K8s node selector settings.  See https://kubernetes.io/docs/user-guide/node-selection/ |  |  |
| `imagePullSecrets` _string array_ | List of secret names to add to the service account as image pull secrets to use for pulling any images in pods that reference this ServiceAccount. Must be set for any cluster configured with private docker registry. |  |  |
| `env` _object (keys:string, values:string)_ | A `key: value` mapping of environment variables to add to the pod |  |  |
| `imagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#pullpolicy-v1-core)_ | Specifies the image pull policy for the Istio images. one of Always, Never, IfNotPresent. Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. Cannot be updated.  More info: https://kubernetes.io/docs/concepts/containers/images#updating-images |  | Enum: [Always Never IfNotPresent]   |
| `multiCluster` _[MultiClusterConfig](#multiclusterconfig)_ | Settings for multicluster. The name of the cluster we are installing in. Note this is a user-defined name, which must be consistent with Istiod configuration. |  |  |
| `terminationGracePeriodSeconds` _integer_ | This value defines: 1. how many seconds kube waits for ztunnel pod to gracefully exit before forcibly terminating it (this value) 2. how many seconds ztunnel waits to drain its own connections (this value - 1 sec) | 30 | Minimum: 0   |
| `revision` _string_ | Configures the revision this control plane is a part of |  |  |
| `caAddress` _string_ | The address of the CA for CSR. |  |  |
| `xdsAddress` _string_ | The customized XDS address to retrieve configuration. |  |  |
| `istioNamespace` _string_ | Specifies the default namespace for the Istio control plane components. |  |  |
| `logLevel` _string_ | Configuration log level of ztunnel binary, default is info. Valid values are: trace, debug, info, warn, error. | info | Enum: [trace debug info warn error]   |
| `logAsJson` _boolean_ | Specifies whether istio components should output logs in json format by adding --log_as_json argument to each container. |  |  |
| `seLinuxOptions` _[SELinuxOptions](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#selinuxoptions-v1-core)_ | Set seLinux options for the ztunnel pod |  |  |
| `updateStrategy` _[DaemonSetUpdateStrategy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#daemonsetupdatestrategy-v1-apps)_ | Defines the update strategy to use when the version in the Ztunnel CR is updated. |  |  |
| `dnsPolicy` _[DNSPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#dnspolicy-v1-core)_ | DNS policy for the ztunnel pod More info: https://kubernetes.io/docs/concepts/services-networking/dns-pod-service/#pod-s-dns-policy |  | Enum: [ClusterFirstWithHostNet ClusterFirst Default None]   |
| `dnsConfig` _[PodDNSConfig](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#poddnsconfig-v1-core)_ | DNS config for the ztunnel pod https://kubernetes.io/docs/concepts/services-networking/dns-pod-service/#pod-dns-config |  |  |


#### ZTunnelGlobalConfig



ZTunnelGlobalConfig is a subset of the Global Configuration used in the Istio ztunnel chart.



_Appears in:_
- [ZTunnelValues](#ztunnelvalues)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `networkPolicy` _[NetworkPolicyConfig](#networkpolicyconfig)_ | Settings related to Kubernetes NetworkPolicy. |  |  |
| `defaultResources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#resourcerequirements-v1-core)_ | Default k8s resources settings for all Istio control plane components.  See https://kubernetes.io/docs/concepts/configuration/manage-compute-resources-container/#resource-requests-and-limits-of-pod-and-container  Deprecated: Marked as deprecated in pkg/apis/values_types.proto. |  |  |
| `hub` _string_ | Specifies the docker hub for Istio images. |  |  |
| `imagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#pullpolicy-v1-core)_ | Specifies the image pull policy for the Istio images. one of Always, Never, IfNotPresent. Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. Cannot be updated.  More info: https://kubernetes.io/docs/concepts/containers/images#updating-images |  | Enum: [Always Never IfNotPresent]   |
| `imagePullSecrets` _string array_ | ImagePullSecrets for the control plane ServiceAccount, list of secrets in the same namespace to use for pulling any images in pods that reference this ServiceAccount. Must be set for any cluster configured with private docker registry. |  |  |
| `logAsJson` _boolean_ | Specifies whether istio components should output logs in json format by adding --log_as_json argument to each container. |  |  |
| `logging` _[GlobalLoggingConfig](#globalloggingconfig)_ | Specifies the global logging level settings for the Istio control plane components. |  |  |
| `tag` _string_ | Specifies the tag for the Istio docker images. |  |  |
| `variant` _string_ | The variant of the Istio container images to use. Options are "debug" or "distroless". Unset will use the default for the given version. |  |  |
| `platform` _string_ | Platform in which Istio is deployed. Possible values are: "openshift" and "gcp" An empty value means it is a vanilla Kubernetes distribution, therefore no special treatment will be considered. |  |  |


#### ZTunnelList (v1)



ZTunnelList contains a list of ZTunnel





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `sailoperator.io/v1` | | |
| `kind` _string_ | `ZTunnelList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[ZTunnel](#ztunnel) array_ |  |  |  |


#### ZTunnelSpec



ZTunnelSpec defines the desired state of ZTunnel



_Appears in:_
- [ZTunnel](#ztunnel)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Defines the version of Istio to install. Must be one of: v1.32-latest, v1.32.2, v1.32.0, v1.31-latest, v1.31.6, v1.31.5, v1.31.4, v1.31.3, v1.31.2, v1.31.1, v1.31.0, master, v1.33.0-alpha.ffc75eb0. | v1.32.2 | Enum: [v1.32-latest v1.32.2 v1.32.0 v1.31-latest v1.31.6 v1.31.5 v1.31.4 v1.31.3 v1.31.2 v1.31.1 v1.31.0 v1.30-latest v1.30.10 v1.30.9 v1.30.8 v1.30.7 v1.30.6 v1.30.5 v1.30.4 v1.30.3 v1.30.2 v1.30.1 v1.30.0 v1.29-latest v1.29.10 v1.29.9 v1.29.8 v1.29.7 v1.29.6 v1.29.5 v1.29.4 v1.29.3 v1.29.2 v1.29.1 v1.29.0 v1.28-latest v1.28.10 v1.28.9 v1.28.8 v1.28.7 v1.28.6 v1.28.5 v1.28.4 v1.28.3 v1.28.2 v1.28.1 v1.28.0 v1.27-latest v1.27.9 v1.27.8 v1.27.7 v1.27.6 v1.27.5 v1.27.4 v1.27.3 v1.27.2 v1.27.1 v1.27.0 v1.26-latest v1.26.8 v1.26.7 v1.26.6 v1.26.5 v1.26.4 v1.26.3 v1.26.2 v1.26.1 v1.26.0 v1.25-latest v1.25.5 v1.25.4 v1.25.3 v1.25.2 v1.25.1 v1.24-latest v1.24.6 v1.24.5 v1.24.4 v1.24.3 v1.24.2 v1.24.1 v1.24.0 master v1.33.0-alpha.ffc75eb0]   |
| `namespace` _string_ | Namespace to which the Istio ztunnel component should be installed. | ztunnel |  |
| `values` _[ZTunnelValues](#ztunnelvalues)_ | Defines the values to be passed to the Helm charts when installing Istio ztunnel. |  |  |
| `targetRef` _[TargetReference](#targetreference)_ | The Istio control plane that this ZTunnel instance is associated with. Valid references are Istio and IstioRevision resources, Istio resources are always resolved to their current active revision. Values relevant for ZTunnel will be copied from the referenced IstioRevision resource, these are `spec.values.global`, `spec.values.meshConfig`, `spec.values.revision`. Any user configuration in the ZTunnel spec will always take precedence over the settings copied from the Istio resource, however. |  |  |


#### ZTunnelStatus



ZTunnelStatus defines the observed state of ZTunnel



_Appears in:_
- [ZTunnel](#ztunnel)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the most recent generation observed for this ZTunnel object. It corresponds to the object's generation, which is updated on mutation by the API Server. The information in the status pertains to this particular generation of the object. |  |  |
| `conditions` _[StatusCondition](#statuscondition) array_ | Represents the latest available observations of the object's current state. |  |  |
| `state` _[ZTunnelConditionReason](#ztunnelconditionreason)_ | Reports the current state of the object. |  |  |
| `istioRevision` _string_ | IstioRevision stores the name of the referenced IstioRevision |  |  |


#### ZTunnelValues







_Appears in:_
- [ZTunnelSpec](#ztunnelspec)
- [ZTunnelSpec](#ztunnelspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `ztunnel` _[ZTunnelConfig](#ztunnelconfig)_ | Configuration for the Istio ztunnel plugin. |  |  |
| `global` _[ZTunnelGlobalConfig](#ztunnelglobalconfig)_ | Part of the global configuration applicable to the Istio ztunnel component. |  |  |


#### ZoneAwareLoadBalancerSetting



Zone Aware Load Balancer automatically routes traffic to endpoints in the same
availability zone as the downstream proxy, reducing cross-zone latency and
inter-zone data transfer costs. Unlike
[LocalityLoadBalancerSetting](#LocalityLoadBalancerSetting), which requires
explicitly specifying traffic weights per locality, Zone Aware Load Balancer
automatically calculates routing percentages based on the relative number of
upstream endpoints in each zone — no manual distribution configuration is
needed.


When the local zone has proportionally fewer endpoints than the share of
traffic it would need to absorb, Envoy automatically overflows the excess to
other zones rather than overloading local endpoints.


Additionally Zone Aware Load Balancer always partitions endpoints by region: the proxy's own region
forms the highest-priority tier and Envoy's automatic zone balancing operates
only among the endpoints within that region. Endpoints in other regions form
lower-priority failover tiers that receive traffic only when the local region is
unhealthy or runs out of capacity. The `failover` and `failoverPriority` fields
only influence how those lower tiers are ordered; the regional partitioning
itself is always applied whenever zone-aware load balancing is enabled.


For proxies to activate Zone Aware Load Balancer all of the following conditions are needed:


  - The downstream proxy is configured with  `ISTIO_META_ENABLE_SELF_DISCOVERY=true`
    (set via `proxyMetadata`).
  - The upstream cluster spans more than one zone.
  - The upstream cluster has at least `minClusterSize` hosts (default 6) in the local region.
  - There is at least one healthy endpoint in the local zone.


If any of these conditions are not met, Envoy falls back to the configured load balancing policy
(e.g. round-robin or least-request) across all endpoints in the local region.


For additional details on the algorithm, refer to Envoy's
[Zone Aware Routing](https://www.envoyproxy.io/docs/envoy/latest/intro/arch_overview/upstream/load_balancing/zone_aware)
documentation.


Note: Zone Aware Load Balancer is not supported on Ambient mode.


The following example enables zone-aware load balancing for the ratings service:


```yaml
apiVersion: networking.istio.io/v1
kind: DestinationRule
metadata:
  name: ratings-zone-aware
spec:
  host: ratings.prod.svc.cluster.local
  trafficPolicy:
    loadBalancer:
      simple: ROUND_ROBIN
      zoneAwareLbSetting:
        enabled: true
```


The following example adds a cross-region failover policy so that when all
endpoints in `us-east` become unhealthy, traffic fails over to `eu-west`
instead of any region globally:


```yaml
apiVersion: networking.istio.io/v1
kind: DestinationRule
metadata:
  name: ratings-zone-aware-failover
spec:
  host: ratings.prod.svc.cluster.local
  trafficPolicy:
    loadBalancer:
      simple: LEAST_REQUEST
      zoneAwareLbSetting:
        enabled: true
        failover:
          - from: us-east
            to: eu-west
          - from: us-west
            to: us-east
    outlierDetection:
      consecutive5xxErrors: 5
      interval: 30s
      baseEjectionTime: 30s
```



_Appears in:_
- [MeshConfig](#meshconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | Enable zone aware load balancing. This is DestinationRule-level and will override mesh-wide settings in entirety, meaning no merging is performed with MeshConfig. |  |  |
| `failover` _[ZoneAwareLoadBalancerSettingFailover](#zoneawareloadbalancersettingfailover) array_ | Optional. Explicitly specifies the region traffic will land on when the endpoints in the local region become unhealthy. Regional partitioning is always applied; this field only customizes the ordering of the cross-region tiers. It may be used on its own, or together with `failoverPriority`, in which case it orders the regional tiers applied on top of the label-based priorities. For this to be effective consider one of the following: - Use together with `OutlierDetection` to detect unhealthy endpoints in the local zone so that traffic fails over to other zones according to the specified priority. - Enable `PILOT_SEND_UNHEALTHY_ENDPOINTS` to allow Envoy to know when endpoints in the local zone are unhealthy and failover according to the specified priority. |  |  |
| `failoverPriority` _string array_ | failoverPriority is an ordered list of labels used to sort endpoints for priority-based load balancing. This supports traffic failover across different groups of endpoints and complements the automatic zone-level routing by allowing label-based priority tiers on top of it.  Regional partitioning is always applied in addition to these labels: within each tier produced by `failoverPriority`, endpoints in the proxy's own region are preferred over endpoints in other regions (ordered by `failover` when it is also set). Because region-, zone-, and subzone-level routing are all handled automatically, `failoverPriority` must not include the `topology.kubernetes.io/region`, `topology.kubernetes.io/zone`, or `topology.istio.io/subzone` labels.  Two kinds of labels can be specified: - Specify only label keys `[key1, key2, key3]`, istio would compare the label values of client with endpoints.   Suppose there are total N label keys `[key1, key2, key3, ...keyN]` specified:    1. Endpoints matching all N labels with the client proxy have priority P(0) i.e. the highest priority.   2. Endpoints matching the first N-1 labels with the client proxy have priority P(1) i.e. second highest priority.   3. By extension of this logic, endpoints matching only the first label with the client proxy has priority P(N-1) i.e. second lowest priority.   4. All the other endpoints have priority P(N) i.e. lowest priority.  - Specify labels with key and value `[key1=value1, key2=value2, key3=value3]`, istio would compare the labels with endpoints.   Suppose there are total N labels `[key1=value1, key2=value2, key3=value3, ...keyN=valueN]` specified:    1. Endpoints matching all N labels have priority P(0) i.e. the highest priority.   2. Endpoints matching the first N-1 labels have priority P(1) i.e. second highest priority.   3. By extension of this logic, endpoints matching only the first label has priority P(N-1) i.e. second lowest priority.   4. All the other endpoints have priority P(N) i.e. lowest priority.  Note: For a label to be considered for match, the previous labels must match, i.e. nth label would be considered matched only if first n-1 labels match.  It can be any label specified on both client and server workloads. The following labels which have special semantic meaning are also supported:    - `topology.istio.io/network` is used to match the network metadata of an endpoint, which can be specified by pod/namespace label `topology.istio.io/network`, sidecar env `ISTIO_META_NETWORK` or MeshNetworks.   - `topology.istio.io/cluster` is used to match the clusterID of an endpoint, which can be specified by pod label `topology.istio.io/cluster` or pod env `ISTIO_META_CLUSTER_ID`.   - `topology.kubernetes.io/region` is used to match the region metadata of an endpoint, which maps to Kubernetes node label `topology.kubernetes.io/region` or the deprecated label `failure-domain.beta.kubernetes.io/region`.   - `topology.kubernetes.io/zone` is used to match the zone metadata of an endpoint, which maps to Kubernetes node label `topology.kubernetes.io/zone` or the deprecated label `failure-domain.beta.kubernetes.io/zone`.   - `kubernetes.io/hostname` is used to match the current node of an endpoint, which maps to Kubernetes node label `kubernetes.io/hostname`.  The below topology config indicates the following priority levels:  ```yaml failoverPriority: - "topology.istio.io/network" - "topology.kubernetes.io/region" - "topology.kubernetes.io/zone" ```  1. endpoints match same [network, region, zone] label with the client proxy have the highest priority. 2. endpoints have same [network, region] label but different [zone] label with the client proxy have the second highest priority. 3. endpoints have same [network] but different [region] labels with the client proxy have the third highest priority. 4. all the other endpoints have the same lowest priority.  Suppose a service associated endpoints reside in multi clusters, the below example represents: 1. endpoints in `clusterA` and has `version=v1` label have P(0) priority. 2. endpoints not in `clusterA` but has `version=v1` label have P(1) priority. 3. all the other endpoints have P(2) priority.  ```yaml failoverPriority: - "version=v1" - "topology.istio.io/cluster=clusterA" ```  Optional. May be combined with `failover` (which then orders the regional tiers applied on top of these label-based priorities). For this to be effective consider one of the following: - Use together with `OutlierDetection` to detect unhealthy endpoints in the local zone so that traffic fails over to other zones according to the specified priority. - Enable `PILOT_SEND_UNHEALTHY_ENDPOINTS` to allow Envoy to know when endpoints in the local zone are unhealthy and failover according to the specified priority. |  |  |
| `minClusterSize` _integer_ | Minimum number of hosts in the upstream cluster's local region required for zone-aware load balancing to be enabled. If the total number of upstream hosts in the local region falls below this value, zone-aware load balancing is disabled for this cluster regardless of other settings. This guards against zone-skew issues that can occur with very small clusters where the uneven distribution of hosts across zones would produce poor load balancing results. If not specified, the default is 6. |  | Minimum: 1   |


#### ZoneAwareLoadBalancerSettingFailover



Specify the traffic failover policy across regions. Since zone and sub-zone
failover is supported by default this only needs to be specified for
regions when the operator needs to constrain traffic failover so that
the default behavior of failing over to any endpoint globally does not
apply. This is useful when failing over traffic across regions would not
improve service health or may need to be restricted for other reasons
like regulatory controls.



_Appears in:_
- [ZoneAwareLoadBalancerSetting](#zoneawareloadbalancersetting)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `from` _string_ | Originating region. |  |  |
| `to` _string_ | Destination region the traffic will fail over to when endpoints in the 'from' region becomes unhealthy. |  |  |



## sailoperator.io/v1alpha1

Package v1alpha1 contains API Schema definitions for the sailoperator.io v1alpha1 API group

### Resource Types
- [MetricsIntegration](#metricsintegration-v1alpha1)
- [MetricsIntegrationList](#metricsintegrationlist-v1alpha1)
- [ZTunnel](#ztunnel-v1alpha1)
- [ZTunnelList](#ztunnellist-v1alpha1)



#### ClusterObservabilityOperatorConfig



ClusterObservabilityOperatorConfig configures the Cluster Observability Operator integration.



_Appears in:_
- [MetricsConfig](#metricsconfig)
- [MetricsIntegrationSpec](#metricsintegrationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `monitoringStackRef` _[NamespacedReference](#namespacedreference)_ | MonitoringStackRef is a reference to a MonitoringStack resource that defines the Prometheus stack used for scraping Istio metrics. |  | Required: \{\}   |


#### MetricsConfig



MetricsConfig configures a metrics backend.



_Appears in:_
- [MetricsIntegrationSpec](#metricsintegrationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[MetricsType](#metricstype)_ | Type specifies the metrics integration type. |  | Enum: [UserWorkloadMonitoring ClusterObservabilityOperator]  Required: \{\}   |
| `userWorkloadMonitoring` _[UserWorkloadMonitoringConfig](#userworkloadmonitoringconfig)_ | UserWorkloadMonitoring configures integration with OpenShift User Workload Monitoring. |  |  |
| `clusterObservabilityOperator` _[ClusterObservabilityOperatorConfig](#clusterobservabilityoperatorconfig)_ | ClusterObservabilityOperator configures integration with the Cluster Observability Operator's MonitoringStack resource for metrics collection. |  |  |


#### MetricsIntegration (v1alpha1)



MetricsIntegration configures metrics collection integrations for Istio and related resources.



_Appears in:_
- [MetricsIntegrationList](#metricsintegrationlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `sailoperator.io/v1alpha1` | | |
| `kind` _string_ | `MetricsIntegration` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[MetricsIntegrationSpec](#metricsintegrationspec)_ |  |  |  |
| `status` _[MetricsIntegrationStatus](#metricsintegrationstatus)_ |  |  |  |


#### MetricsIntegrationConditionReason

_Underlying type:_ _string_

MetricsIntegrationConditionReason represents the reason for a MetricsIntegration condition.



_Appears in:_
- [MetricsIntegrationStatus](#metricsintegrationstatus)

| Field | Description |
| --- | --- |
| `ReconcileError` | MetricsIntegrationReasonReconcileError indicates that the reconciliation of the resource has failed, but will be retried.  |
| `RefNotFound` | MetricsIntegrationReasonReferenceNotFound indicates that the resource referenced by the integration's TargetRefs was not found.  |
| `InvalidSpec` | MetricsIntegrationReasonInvalidSpec indicates that the spec is invalid.  |
| `DuplicateTarget` | MetricsIntegrationReasonDuplicateTarget indicates that a MetricsIntegration already exists for one of the referenced resources.  |
| `NotImplemented` | MetricsIntegrationReasonNotImplemented indicates that the requested integration type is not yet implemented.  |
| `Healthy` | MetricsIntegrationReasonHealthy indicates that the integration has been successfully reconciled.  |




#### MetricsIntegrationList (v1alpha1)



MetricsIntegrationList contains a list of MetricsIntegrations





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `sailoperator.io/v1alpha1` | | |
| `kind` _string_ | `MetricsIntegrationList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[MetricsIntegration](#metricsintegration) array_ |  |  |  |


#### MetricsIntegrationSpec



MetricsIntegrationSpec defines the desired state of MetricsIntegration.


Discriminated union: one rule per type/field pair
(has(<field>) == (self.type == '<Type>')).



_Appears in:_
- [MetricsIntegration](#metricsintegration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `targetRefs` _[TargetReference](#targetreference) array_ | TargetRefs specifies the resources that this integration configures. |  | MinItems: 1  Required: \{\}   |
| `type` _[MetricsType](#metricstype)_ | Type specifies the metrics integration type. |  | Enum: [UserWorkloadMonitoring ClusterObservabilityOperator]  Required: \{\}   |
| `userWorkloadMonitoring` _[UserWorkloadMonitoringConfig](#userworkloadmonitoringconfig)_ | UserWorkloadMonitoring configures integration with OpenShift User Workload Monitoring. |  |  |
| `clusterObservabilityOperator` _[ClusterObservabilityOperatorConfig](#clusterobservabilityoperatorconfig)_ | ClusterObservabilityOperator configures integration with the Cluster Observability Operator's MonitoringStack resource for metrics collection. |  |  |


#### MetricsIntegrationStatus



MetricsIntegrationStatus defines the observed state of MetricsIntegration



_Appears in:_
- [MetricsIntegration](#metricsintegration)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the most recent generation observed for this MetricsIntegration object. It corresponds to the object's generation, which is updated on mutation by the API Server. The information in the status pertains to this particular generation of the object. |  |  |
| `conditions` _[StatusCondition](#statuscondition) array_ | Represents the latest available observations of the object's current state. |  |  |
| `state` _[MetricsIntegrationConditionReason](#metricsintegrationconditionreason)_ | Reports the current state of the object. |  |  |


#### MetricsType

_Underlying type:_ _string_

MetricsType identifies the type of metrics integration.

_Validation:_
- Enum: [UserWorkloadMonitoring ClusterObservabilityOperator]

_Appears in:_
- [MetricsConfig](#metricsconfig)
- [MetricsIntegrationSpec](#metricsintegrationspec)

| Field | Description |
| --- | --- |
| `UserWorkloadMonitoring` | MetricsTypeUserWorkloadMonitoring integrates Istio with OpenShift User Workload Monitoring.  |
| `ClusterObservabilityOperator` | MetricsTypeClusterObservabilityOperator integrates Istio with a Cluster Observability Operator MonitoringStack.  |


#### NamespacedReference



NamespacedReference references a namespaced Kubernetes object.



_Appears in:_
- [ClusterObservabilityOperatorConfig](#clusterobservabilityoperatorconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name is the name of the referenced object. |  | MaxLength: 253  MinLength: 1  Required: \{\}   |
| `namespace` _string_ | Namespace is the namespace of the referenced object. |  | MaxLength: 63  MinLength: 1  Required: \{\}   |


#### TargetReference



TargetReference identifies a resource that the integration configures.



_Appears in:_
- [MetricsIntegrationSpec](#metricsintegrationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `kind` _string_ | Kind is the kind of the target resource. Currently only Istio is supported; additional kinds may be added as more integration types are implemented. |  | Enum: [Istio]  Required: \{\}   |
| `name` _string_ | Name is the name of the target resource. |  | MaxLength: 253  MinLength: 1  Required: \{\}   |
| `namespace` _string_ | Namespace is the namespace of the target resource. Only required for namespace-scoped resources. |  | MaxLength: 63   |


#### UserWorkloadMonitoringConfig



UserWorkloadMonitoringConfig configures the OpenShift User Workload Monitoring integration.



_Appears in:_
- [MetricsConfig](#metricsconfig)
- [MetricsIntegrationSpec](#metricsintegrationspec)



#### ZTunnel (v1alpha1)



ZTunnel represents a deployment of the Istio ztunnel component.



_Appears in:_
- [ZTunnelList](#ztunnellist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `sailoperator.io/v1alpha1` | | |
| `kind` _string_ | `ZTunnel` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[ZTunnelSpec](#ztunnelspec)_ |  | \{ namespace:ztunnel profile:ambient version:v1.32.2 \} |  |
| `status` _[ZTunnelStatus](#ztunnelstatus)_ |  |  |  |


#### ZTunnelConditionReason

_Underlying type:_ _string_

ZTunnelConditionReason represents the reason for a ZTunnel condition.



_Appears in:_
- [ZTunnelStatus](#ztunnelstatus)

| Field | Description |
| --- | --- |
| `ReconcileError` | ZTunnelReasonReconcileError indicates that the reconciliation of the resource has failed, but will be retried.  |
| `DaemonSetNotReady` | ZTunnelDaemonSetNotReady indicates that the ztunnel DaemonSet is not ready.  |
| `ReadinessCheckFailed` | ZTunnelReasonReadinessCheckFailed indicates that the DaemonSet readiness status could not be ascertained.  |
| `Healthy` | ZTunnelReasonHealthy indicates that the control plane is fully reconciled and that all components are ready.  |




#### ZTunnelList (v1alpha1)



ZTunnelList contains a list of ZTunnel





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `sailoperator.io/v1alpha1` | | |
| `kind` _string_ | `ZTunnelList` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  |  |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.25/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[ZTunnel](#ztunnel) array_ |  |  |  |


#### ZTunnelSpec



ZTunnelSpec defines the desired state of ZTunnel



_Appears in:_
- [ZTunnel](#ztunnel)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `version` _string_ | Defines the version of Istio to install. Must be one of: v1.32-latest, v1.32.2, v1.32.0, v1.31-latest, v1.31.6, v1.31.5, v1.31.4, v1.31.3, v1.31.2, v1.31.1, v1.31.0, master, v1.33.0-alpha.ffc75eb0. | v1.32.2 | Enum: [v1.32-latest v1.32.2 v1.32.0 v1.31-latest v1.31.6 v1.31.5 v1.31.4 v1.31.3 v1.31.2 v1.31.1 v1.31.0 v1.30-latest v1.30.10 v1.30.9 v1.30.8 v1.30.7 v1.30.6 v1.30.5 v1.30.4 v1.30.3 v1.30.2 v1.30.1 v1.30.0 v1.29-latest v1.29.10 v1.29.9 v1.29.8 v1.29.7 v1.29.6 v1.29.5 v1.29.4 v1.29.3 v1.29.2 v1.29.1 v1.29.0 v1.28-latest v1.28.10 v1.28.9 v1.28.8 v1.28.7 v1.28.6 v1.28.5 v1.28.4 v1.28.3 v1.28.2 v1.28.1 v1.28.0 v1.27-latest v1.27.9 v1.27.8 v1.27.7 v1.27.6 v1.27.5 v1.27.4 v1.27.3 v1.27.2 v1.27.1 v1.27.0 v1.26-latest v1.26.8 v1.26.7 v1.26.6 v1.26.5 v1.26.4 v1.26.3 v1.26.2 v1.26.1 v1.26.0 v1.25-latest v1.25.5 v1.25.4 v1.25.3 v1.25.2 v1.25.1 v1.24-latest v1.24.6 v1.24.5 v1.24.4 v1.24.3 v1.24.2 v1.24.1 v1.24.0 master v1.33.0-alpha.ffc75eb0]   |
| `profile` _string_ | The built-in installation configuration profile to use. The 'default' profile is 'ambient' and it is always applied. Must be one of: ambient, default, demo, empty, external, preview, remote, stable. | ambient | Enum: [ambient default demo empty external openshift-ambient openshift preview remote stable]   |
| `namespace` _string_ | Namespace to which the Istio ztunnel component should be installed. | ztunnel |  |
| `values` _[ZTunnelValues](#ztunnelvalues)_ | Defines the values to be passed to the Helm charts when installing Istio ztunnel. |  |  |


#### ZTunnelStatus



ZTunnelStatus defines the observed state of ZTunnel



_Appears in:_
- [ZTunnel](#ztunnel)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | ObservedGeneration is the most recent generation observed for this ZTunnel object. It corresponds to the object's generation, which is updated on mutation by the API Server. The information in the status pertains to this particular generation of the object. |  |  |
| `conditions` _[StatusCondition](#statuscondition) array_ | Represents the latest available observations of the object's current state. |  |  |
| `state` _[ZTunnelConditionReason](#ztunnelconditionreason)_ | Reports the current state of the object. |  |  |




## Conditions Reference

Each resource has a set of conditions in its status that indicate its current state.
The `status` of each condition is one of `True`, `False`, or `Unknown`.

### Istio

**`Reconciled`** — IstioConditionReconciled signifies whether the controller has successfully reconciled the resources defined through the CR.

| Reason | Description |
| --- | --- |
| `ReconcileError` | IstioReasonReconcileError indicates that the reconciliation of the resource has failed, but will be retried. |

**`Ready`** — IstioConditionReady signifies whether any Deployment, StatefulSet, etc. resources are Ready.

| Reason | Description |
| --- | --- |
| `ActiveRevisionNotFound` | IstioReasonRevisionNotFound indicates that the active IstioRevision is not found. |
| `FailedToGetActiveRevision` | IstioReasonFailedToGetActiveRevision indicates that a failure occurred when getting the active IstioRevision |
| `IstiodNotReady` | IstioReasonIstiodNotReady indicates that the control plane is fully reconciled, but istiod is not ready. |
| `RemoteIstiodNotReady` | IstioReasonRemoteIstiodNotReady indicates that the control plane is fully reconciled, but the remote istiod is not ready. |
| `ReadinessCheckFailed` | IstioReasonReadinessCheckFailed indicates that readiness could not be ascertained. |

**`DependenciesHealthy`** — IstioConditionDependenciesHealthy signifies whether the dependencies required by this Istio are healthy. For example, an Istio with spec.values.pilot.cni.enabled=true requires the IstioCNI resource to be deployed and ready for the Istio revision to be considered healthy. The DependenciesHealthy condition is used to indicate that the IstioCNI resource is healthy.

| Reason | Description |
| --- | --- |
| `IstioCNINotFound` | IstioReasonIstioCNINotFound indicates that the IstioCNI resource is not found. |
| `IstioCNINotHealthy` | IstioReasonIstioCNINotHealthy indicates that the IstioCNI resource is not healthy. |
| `DependencyCheckFailed` | IstioReasonDependencyCheckFailed indicates that the status of the dependencies could not be ascertained. |

*General reasons:*

| Reason | Description |
| --- | --- |
| `Healthy` | IstioReasonHealthy indicates that the control plane is fully reconciled and that all components are ready. |

### IstioRevision

**`Reconciled`** — IstioRevisionConditionReconciled signifies whether the controller has successfully reconciled the resources defined through the CR.

| Reason | Description |
| --- | --- |
| `ReconcileError` | IstioRevisionReasonReconcileError indicates that the reconciliation of the resource has failed, but will be retried. |

**`Ready`** — IstioRevisionConditionReady signifies whether any Deployment, StatefulSet, etc. resources are Ready.

| Reason | Description |
| --- | --- |
| `IstiodNotReady` | IstioRevisionReasonIstiodNotReady indicates that the control plane is fully reconciled, but istiod is not ready. |
| `NameAlreadyExists` | IstioRevisionTagNameAlreadyExists indicates that a IstioRevisionTag with the same name as the IstioRevision already exists. |
| `RemoteIstiodNotReady` | IstioRevisionReasonRemoteIstiodNotReady indicates that the remote istiod is not ready. |
| `ReadinessCheckFailed` | IstioRevisionReasonReadinessCheckFailed indicates that istiod readiness status could not be ascertained. |

**`InUse`** — IstioRevisionConditionInUse signifies whether any workload is configured to use the revision.

| Reason | Description |
| --- | --- |
| `ReferencedByWorkloads` | IstioRevisionReasonReferencedByWorkloads indicates that the revision is referenced by at least one pod or namespace. |
| `NotReferencedByAnything` | IstioRevisionReasonNotReferenced indicates that the revision is not referenced by any pod or namespace. |
| `UsageCheckFailed` | IstioRevisionReasonUsageCheckFailed indicates that the operator could not check whether any workloads use the revision. |

**`DependenciesHealthy`** — IstioRevisionConditionDependenciesHealthy signifies whether the dependencies required by this IstioRevision are healthy. For example, an IstioRevision with spec.values.pilot.cni.enabled=true requires the IstioCNI resource to be deployed and ready for the Istio revision to be considered healthy. The DependenciesHealthy condition is used to indicate that the IstioCNI resource is healthy.

| Reason | Description |
| --- | --- |
| `IstioCNINotFound` | IstioRevisionReasonIstioCNINotFound indicates that the IstioCNI resource is not found. |
| `IstioCNINotHealthy` | IstioRevisionReasonIstioCNINotHealthy indicates that the IstioCNI resource is not healthy. |
| `ZTunnelNotFound` | IstioRevisionReasonZTunnelNotFound indicates that the ZTunnel resource is not found. |
| `ZTunnelNotHealthy` | IstioRevisionReasonZTunnelNotHealthy indicates that the ZTunnel resource is not healthy. |
| `DependencyCheckFailed` | IstioRevisionDependencyCheckFailed indicates that the status of the dependencies could not be ascertained. |

*General reasons:*

| Reason | Description |
| --- | --- |
| `Healthy` | IstioRevisionReasonHealthy indicates that the control plane is fully reconciled and that all components are ready. |

### IstioRevisionTag

**`Reconciled`** — IstioRevisionConditionReconciled signifies whether the controller has successfully reconciled the resources defined through the CR.

| Reason | Description |
| --- | --- |
| `NameAlreadyExists` | IstioRevisionTagNameAlreadyExists indicates that an IstioRevision with the same name as the IstioRevisionTag already exists. |
| `RefNotFound` | IstioRevisionTagReasonReferenceNotFound indicates that the resource referenced by the tag's TargetRef was not found |
| `ReconcileError` | IstioRevisionReasonReconcileError indicates that the reconciliation of the resource has failed, but will be retried. |

**`InUse`** — IstioRevisionConditionInUse signifies whether any workload is configured to use the revision.

| Reason | Description |
| --- | --- |
| `ReferencedByWorkloads` | IstioRevisionReasonReferencedByWorkloads indicates that the revision is referenced by at least one pod or namespace. |
| `NotReferencedByAnything` | IstioRevisionReasonNotReferenced indicates that the revision is not referenced by any pod or namespace. |
| `UsageCheckFailed` | IstioRevisionReasonUsageCheckFailed indicates that the operator could not check whether any workloads use the revision. |

*General reasons:*

| Reason | Description |
| --- | --- |
| `Healthy` | IstioRevisionTagReasonHealthy indicates that the revision tag has been successfully reconciled and is in use. |

### IstioCNI

**`Reconciled`** — IstioCNIConditionReconciled signifies whether the controller has successfully reconciled the resources defined through the CR.

| Reason | Description |
| --- | --- |
| `ReconcileError` | IstioCNIReasonReconcileError indicates that the reconciliation of the resource has failed, but will be retried. |

**`Ready`** — IstioCNIConditionReady signifies whether the istio-cni-node DaemonSet is ready.

| Reason | Description |
| --- | --- |
| `DaemonSetNotReady` | IstioCNIDaemonSetNotReady indicates that the istio-cni-node DaemonSet is not ready. |
| `ReadinessCheckFailed` | IstioCNIReasonReadinessCheckFailed indicates that the DaemonSet readiness status could not be ascertained. |

*General reasons:*

| Reason | Description |
| --- | --- |
| `Healthy` | IstioCNIReasonHealthy indicates that the control plane is fully reconciled and that all components are ready. |

### ZTunnel

**`Reconciled`** — ZTunnelConditionReconciled signifies whether the controller has successfully reconciled the resources defined through the CR.

| Reason | Description |
| --- | --- |
| `ReconcileError` | ZTunnelReasonReconcileError indicates that the reconciliation of the resource has failed, but will be retried. |

**`Ready`** — ZTunnelConditionReady signifies whether the ztunnel DaemonSet is ready.

| Reason | Description |
| --- | --- |
| `DaemonSetNotReady` | ZTunnelDaemonSetNotReady indicates that the ztunnel DaemonSet is not ready. |
| `ReadinessCheckFailed` | ZTunnelReasonReadinessCheckFailed indicates that the DaemonSet readiness status could not be ascertained. |

*General reasons:*

| Reason | Description |
| --- | --- |
| `Healthy` | ZTunnelReasonHealthy indicates that the control plane is fully reconciled and that all components are ready. |

