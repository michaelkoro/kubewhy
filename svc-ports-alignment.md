To programmatically validate Service-to-Pod port alignment and catch duplicate named ports across containers, loop through the Service's selector-matched Pods and cross-check every targetPort against the Pod's containers and live listening sockets.

Pseudocode: Service & Multi-Container Pod Port Validator

text
FUNCTION validate_service_ports(service, cluster_pods):
    # 1. Find all Pods matching the Service's label selector
    matching_pods = FILTER(cluster_pods, pod => pod.labels CONTAINS service.selector)
    
    IF matching_pods IS EMPTY:
        LOG_ERROR("No Pods match Service selector. Endpoints will be empty.")
        RETURN

    FOR EACH pod IN matching_pods:
        # 2. Check for duplicate port names & port collisions across all containers in the Pod
        seen_port_names = MAP()      # port_name -> container_name
        declared_ports = MAP()       # port_name -> (container_name, container_port, protocol)

        FOR EACH container IN pod.spec.containers:
            FOR EACH c_port IN container.ports:
                IF c_port.name IS NOT NULL:
                    IF c_port.name IN seen_port_names:
                        LOG_WARNING("Duplicate port name '" + c_port.name + "' in Pod " + pod.name + 
                                    " across containers: " + seen_port_names[c_port.name] + " and " + container.name +
                                    ". Only the first container will receive traffic.")
                    ELSE:
                        seen_port_names[c_port.name] = container.name
                        declared_ports[c_port.name] = (container.name, c_port.containerPort, c_port.protocol)

        # 3. Validate each Service port against the Pod
        FOR EACH svc_port IN service.spec.ports:
            target = svc_port.targetPort OR svc_port.port  # Defaults to svc_port.port if omitted
            resolved_port_num = NULL

            # Case A: targetPort is a named port (string)
            IF target IS STRING:
                IF target NOT IN declared_ports:
                    LOG_ERROR("Service targetPort '" + target + "' not found in any container of Pod " + pod.name)
                    CONTINUE
                
                (owner_container, resolved_port_num, proto) = declared_ports[target]
                IF proto != svc_port.protocol:
                    LOG_ERROR("Protocol mismatch on port '" + target + "': Service expects " + svc_port.protocol + ", Pod has " + proto)

            # Case B: targetPort is a numeric port (integer)
            ELSE IF target IS INTEGER:
                resolved_port_num = target

            # 4. (Optional/Runtime) Verify the app is actually listening on resolved_port_num
            # Inspect Pod's network namespace (e.g., /proc/net/tcp or `ss -tulpn` inside any container)
            listening_sockets = GET_POD_LISTENING_SOCKETS(pod)  # Returns list of (bind_ip, port, protocol)

            match = FIND(listening_sockets, s => s.port == resolved_port_num AND s.protocol == svc_port.protocol)
            IF match IS NULL:
                LOG_ERROR("Nothing is listening on port " + resolved_port_num + " inside Pod " + pod.name)
            ELSE IF match.bind_ip == "127.0.0.1" OR match.bind_ip == "::1":
                LOG_ERROR("Process in Pod " + pod.name + " is bound to localhost (" + match.bind_ip + ":" + resolved_port_num + 
                          "). Service traffic will be refused unless bound to 0.0.0.0 or ::")
            ELSE:
                LOG_OK("Service port " + svc_port.port + " -> Pod " + pod.name + ":" + resolved_port_num + " is valid.")
Use code with caution.

Key Edge Cases Handled Above

• Omitted targetPort: Falls back to svc_port.port (target = svc_port.targetPort OR svc_port.port), matching Kubernetes' default behavior.
• First-Match Precedence: Mimics the Kubernetes Endpoints controller by storing only the first occurrence of a duplicate c_port.name in declared_ports while flagging the shadowed container.
• Runtime Socket Verification: Catches apps that declare containerPort: 8080 in YAML but actually crash, listen on 8081, or bind exclusively to 127.0.0.1. (Note: If using a sidecar proxy like Istio/Envoy, binding the main app to 127.0.0.1 is expected as long as the Service points to the sidecar's 0.0.0.0 port).