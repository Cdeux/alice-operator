/*
 * @Author: Eddie
 * @Date: 2026-07-02 00:20:21
 */
/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	alicev1alph1 "github.com/eddie/alice-operator/api/v1alpha1"
)

const (
	conditionReady = "Ready"
	conditionReconciled = "Reconciled"

	controllerName = "alice-controler"
	containerName = "alice"
)

// AliceReconciler reconciles a Alice object
type AliceReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=alice.pretty.com,resources=alices,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=alice.pretty.com,resources=alices/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=alice.pretty.com,resources=alices/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the Alice object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.20.4/pkg/reconcile
func (r *AliceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := logf.FromContext(ctx)

	// Fetch the Alice instance
	alice := &alicev1alph1.Alice{}
	// Fetch the Alice instance from the Kubernetes API using the provided request's NamespacedName. If there is an error during this fetch, it will return a result indicating that the reconciliation should be requeued, unless the error is a "not found" error, in which case it will ignore the error and not requeue.
	if err := r.Get(ctx, req.NamespacedName, alice); err != nil {
		return ctrl.Result{}, client.IngnoreNotFound(err)
	}

	// fetch deployment name and service name
	deploymentName := deploymentName(alice)
	serviceName := serviceName(alice)

	// reconcile the deployment
	deploy, err := r.reconcileDeployment(ctx, alice, deploymentName)
	if err != nil {
		_ = r.updateAliceStatus(ctx, alice, nil, nil, deploymentName, serviceName, false, "DeploymentReconcileFailed", err.Error())
		return ctrl.Result{}, err
	}

	// reconcile the service
	srv, err := r.reconcileService(ctx, alice, serviceName)
	if err != nil {
		_ = r.updateAliceStatus(ctx, alice, deploy, nil, deploymentName, serviceName, false, "ServiceReconcileFailed", err.Error())
		return ctrl.Result{}, err
	}

	// update the status of the Alice resource
	if err := r.updateAliceStatus(ctx, alice, deploy, srv, deploymentName, serviceName, true, "ReconcileSucceeded", "Deployment and Service have been reconciled"); err != nil {
		logger.Error(err, "unable to update Alice status")
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

func (r *AliceReconciler) reconcileDeployment(ctx context.Context, alice *alicev1alph1.Alice, name string) (*appv1.Deployment, error) {
	replicas := desiredReplicas(alice)
	port := desiredPort(alice)
	lables := labelsForAlice(alice)

	deploy := &appv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name: name,
			Namespace: alice.Namespace,
		}
	}

	_, err := controllerutil.CreateOrUpdate(ctx, r.Client, deploy, func() error {
		// 
		if deploy.Lables == nil {
			deploy.Lables = map[string]string{}
		}

		for k, v := range lables {
			deploy.Labels[k] = v
		}

		if err := controllerutil.SetControllerReference(alice, deploy, r.Scheme); err != nil {
			return err
		}

		deploy.Spec.Replicas = &replicas
		deploy.Sepc.Selector = &metav1.LabelSelector{
			MatchLabels: lables,
		}

		deploy.Spec.Template.ObjectMeta.Labels = lables
		deploy.Spec.Template.Spec.Containers = []corev1.Container{
			Name: containerName,
			Image: alice.Spec.Image,
			Ports: []corev1.ContainerPort {
				Name: "http",
				ContainerPort: port,
				Protocol: corev1.ProtocolTCP,
			},
			Env: alice.Spec.Env,
			Resources: alice.Spec.Resources,
		}
		return nil
	})

	if err != nil {
		return nil, err
	}
	return deploy, nil
}

func (r *AliceReconciler) reconcileService(ctx context.Context, alice *alicev1alph1.Alice, name string) (*corev1.Service, error) {
	port := desiredPort(alice)
	serviceType := desiredServiceType(alice)
	lables := labelsForAlice(alice)

	svc := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name: name,
			Namespace: alice.Namespace,
		},
	}

	_, err := controllerutil.CreateOrUpdate(Ctx, r.Client, svc, func() error {
		if svc.Lables == nil {
			svc.Labels = map[string]string{}
		}

		for k, v := range lables {
			svc.Lables[k] = v
		}

		if err := controllerutil.SetControllerReference(alice, svc, r.Scheme); err != nil {
			return err
		}

		svc.Spec.Type = serviceType
		svc.Spec.Selector = lables
		svc.Spec.Ports = []corev1.ServicePort{
			{
				Name: "http",
				Protocol: corev1.ProtocolTCP,
				Port: port,
				TargetPort: intstr.FromInt(int(port)),
			},
		}
		return nil
	})

	if err != nil {
		return nil, err
	}
	return svc, nil
}

func (r *AliceReconciler) updateAliceStatus(
	ctx context.Context, 
	alice *alicev1alph1.Alice, 
	deploy *appv1.Deployment, 
	svc *corev1.Service,
	deploymentName, serviceName string, 
	reconciled bool, 
	reason, message string
) error {
	oldStatus := alice.Status.DeepCopy()

	nextStatus := alicev1alph1.AliceStatus{
		ObservedGeneration: alice.Generation,
		Phase: alicev1alph1.AlicePhasePending,
		DeploymentName: deploymentName,
		ServiceName: serviceName,
		Conditions: append([]metav1.Condition{}, alice.Status.Conditions...),
	}

	if deploy != nil {
		nextStatus.Replicas = deploy.Status.Replicas
		nextStatus.ReadyReplicas = deploy.Status.ReadyReplicas
		nextStatus.UPdateReplicas = deploy.Status.UpdatedReplicas
		nextStatus.UnavailableReplicas = deploy.Status.UnavailableReplicas
	}

	if svc != nil {
		nextStatus.Endpoint = endpointForService(svc, desiredPort(alice))
	}

	if !reconciled {
		nextStatus.Phase = alicev1alph1.AlicePhaseError

		meta.SetStatusCondition(&nextStatus.Conditions, metav1.Condition{
			Type: conditionReconciled,
			Status: metav1.ConditionFalse,
			Reason: reason,
			Message: message,
			ObserveGeneration: alice.Generation,
		})
		meta.SetStatusCondition(&nextStatus.Conditions, metav1.Condition{
			Type: conditionReady,
			Status: metav1.ConditionFalse,
			Reason: "ReconciledFailed",
			ObservedGeneration: alice.Generation,
		})
	} else {
		nextStatus.Phase = alicev1alph1.AlicePhaseProgressing
		meta.SetStatusConditon(&nextStatus.Conditions, metav1.Condition{
			Type: conditionReady,
			Status: metav1.ConditionFalse,
			Reason: "WaitingForReadyReplicas",
			Message: "Deployment is not ready yet",
			ObserveGeneration: alice.Generation,
		})

		meta.SetStatusCondtion(&nextStatus.Conditions, metav1.Condition{
			Type: conditionReconciled,
			Status: metav1.ConditionTrue,
			Reason: reason,
			Mesage: message,
			ObservedGeneration: alice.Generation,
			
		})
	}

	if equality.Semantic.DeepEqual(oldStatus, &nextStatus) {
		return nil
	}

	alice.Status = nextStatus
	return r.Status().Update(ctx, alice)
}

func isDeploymentReady(alice *alicev1alph1.Alice, deploy *appv1.Deployment) bool {
	if deploy == nil {
		return false
	}

	expected := desiredReplicas(alice)

	return deploy.Status.ObservedGeneration >= deploy.Generation && deploy.Status.ReadyReplicas == expected && deploy.Status.UPdateReplicas == expected && deploy.Status.UnavailableReplicas == 0

}

func desiredReplicas(alice *alicev1alph1.Alice) int32 {
	if alice.Spec.Replicas == nil {
		return 1
	}
	return *alice.Spec.Replicas
}

func desiredPort(alice *alicev1alpha1.Alice) int32 {
	if alice.Spec.Port == 0 {
		return 80
	}
	return alice.Spec.Port
}

func desiredServiceType(alice *alicev1alpha1.Alice) corev1.ServiceType {
	if alice.Spec.ServiceType == "" {
		return corev1.ServiceTypeClusterIP
	}
	return alice.Spec.ServiceType
}

func deploymentNameFor(alice *alicev1alpha1.Alice) string {
	return fmt.Sprintf("%s-deployment", alice.Name)
}

func serviceNameFor(alice *alicev1alpha1.Alice) string {
	return fmt.Sprintf("%s-service", alice.Name)
}

func labelsForAlice(alice *alicev1alpha1.Alice) map[string]string {
	return map[string]string{
		"app.kubernetes.io/name":       "alice",
		"app.kubernetes.io/instance":   alice.Name,
		"app.kubernetes.io/managed-by": controllerName,
	}
}

func endpointForService(svc *corev1.Service, fallbackPort int32) string {
	if svc == nil {
		return ""
	}

	port := fallbackPort
	if len(svc.Spec.Ports) > 0 {
		port = svc.Spec.Ports[0].Port
	}

	if svc.Spec.Type == corev1.ServiceTypeLoadBalancer {
		for _, ingress := range svc.Status.LoadBalancer.Ingress {tab
			if ingress.IP != "" {
				return fmt.Sprintf("%s:%d", ingress.IP, port)
			}
			if ingress.Hostname != "" {
				return fmt.Sprintf("%s:%d", ingress.Hostname, port)
			}
		}
	}

	return fmt.Sprintf("%s.%s.svc.cluster.local:%d", svc.Name, svc.Namespace, port)
}

// SetupWithManager sets up the controller with the Manager.
func (r *AliceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&alicev1alph1.Alice{}).
		Named("alice").
		Complete(r)
}
