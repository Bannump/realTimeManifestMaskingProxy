# ArgoCD deployment

1. Install ArgoCD (if not already):
   ```bash
   kubectl create namespace argocd
   kubectl apply -n argocd -f https://raw.githubusercontent.com/argoproj/argo-cd/stable/manifests/install.yaml
   ```

2. Update `application.yaml`: set `spec.source.repoURL` to your Git repo URL.

3. Apply the Application (after pushing manifests to Git):
   ```bash
   kubectl apply -f argocd/application.yaml
   ```

4. Or deploy without ArgoCD (direct apply with Kustomize):
   ```bash
   kubectl apply -k kubernetes/
   ```
   Ensure images are built and loaded (e.g. into minikube or your registry).
