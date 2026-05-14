/*
Copyright 2024.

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
	"fmt"
	"time"

	//"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/tools/record"

	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	//"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"

	// "sigs.k8s.io/controller-runtime/pkg/event"
	// "sigs.k8s.io/controller-runtime/pkg/predicate"

	//	"sigs.k8s.io/controller-runtime/pkg/log"

	apiv1alpha1 "github.com/kasisubbarayudu/operator/api/v1alpha1"
)

// HindReconciler reconciles a Hind object
type HindReconciler struct {
	client.Client
	Scheme   *runtime.Scheme
	Recorder record.EventRecorder
	Cache    cache.Cache
}

//+kubebuilder:rbac:groups=api.kashi.com,resources=hinds,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=api.kashi.com,resources=hinds/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=api.kashi.com,resources=hinds/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the Hind object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.15.0/pkg/reconcile

// containsString checks if a slice contains a specific string
func containsString(slice []string, s string) bool {
	for _, item := range slice {
		if item == s {
			return true
		}
	}
	return false
}

func (r *HindReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	fmt.Println("------------------------------------------------------")
	fmt.Println("Hind controller started")
	fmt.Printf("Printing cache: %T\n", r.Cache)

	instance := apiv1alpha1.Hind{}
	fmt.Println("Kashi-ns: ", req.NamespacedName)
	err := r.Get(ctx, req.NamespacedName, &instance)
	fmt.Println("err: ", err)
	if err != nil {
		fmt.Println("Not found ...")
		fmt.Println("------------------------------------------------------")
		return ctrl.Result{}, nil
	}
	//nodeList := corev1.NodeList{}
	//label := map[string]string{}
	//labelSelector := labels.SelectorFromSet(label)
	//listOpts := client.ListOptions{Namespace: "", LabelSelector: labelSelector}
	//_ = r.List(ctx, &nodeList, &listOpts)
	//fmt.Println(nodeList.Items[0].Name)

	fmt.Println("printing resource name and finalisers : ", instance.Finalizers)
	// if !containsString(instance.ObjectMeta.Finalizers, "my.finalizer") {
	// 	instance.ObjectMeta.Finalizers = append(instance.ObjectMeta.Finalizers, "my.finalizer")
	// 	if err := r.Update(ctx, &instance); err != nil {
	// 		return ctrl.Result{}, err
	// 	}
	// }
	// fmt.Println("Printing deletion stamp ", instance.ObjectMeta.GetDeletionTimestamp())
	// if !instance.ObjectMeta.GetDeletionTimestamp().IsZero() {
	// 	instance.ObjectMeta.Finalizers = []string{}
	// 	if err := r.Update(ctx, &instance); err != nil {
	// 		fmt.Println("Failed to update instance after removing finalizer:", err)
	// 		return ctrl.Result{}, err
	// 	}
	// 	fmt.Println("Finalizer removed, resource deleted from etcd")
	// 	return ctrl.Result{}, nil
	// }
	labels := map[string]string{
		"app": "test",
	}
	var replicas int32
	replicas = 1
	deployment := appsv1.Deployment{
		ObjectMeta: v1.ObjectMeta{
			Name:      "test-deploy",
			Namespace: "default",
			Labels:    labels,
			// OwnerReferences: []v1.OwnerReference{
			// 	*v1.NewControllerRef(cr, schema.GroupVersionKind{
			// 		Group:   v1.GroupVersion.Group,
			// 		Version: v1.GroupVersion.Version,
			// 		Kind:    "Pmnsystem",
			// 	}),
			// },
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &v1.LabelSelector{
				MatchLabels: labels,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: v1.ObjectMeta{
					Labels: labels,
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{
							Name:  "hind",
							Image: instance.Spec.Image,
						},
					},
				},
			},
		},
	}
	err = r.Get(ctx, types.NamespacedName{
		Namespace: "default",
		Name:      "test-deploy",
	}, &deployment)

	if err != nil {
		//r.Recorder.Event(&instance, corev1.EventTypeNormal, "CreatingDeployment", "Creating a new deployment for Hind")

		fmt.Printf("Printing isntance: %+v\n", instance)
		if err := ctrl.SetControllerReference(&instance, &deployment, r.Scheme); err != nil {
			fmt.Println("Failed to set ctrl ref")
			return ctrl.Result{}, nil
		}
		fmt.Println("deployment not found && creating....")
		r.Create(ctx, &deployment)
		message := fmt.Sprintf("Deployment created with name: %s", deployment.ObjectMeta.Name)
		instance.Status.Message = message
		if err = r.Status().Update(ctx, &instance); err != nil {
			fmt.Println("Failed to update status")
		}
		//r.Recorder.Event(&instance, corev1.EventTypeNormal, "DeploymentCreated", "Deploymenbt created with name: "+deployment.ObjectMeta.Name)
	}
	// else{
	// 	r.Recorder.Event(&instance, corev1.EventTypeWarning, "DeploymentExists", "Deployment already exists for Hind")
	// 	fmt.Println("deployment found, skipping creation")
	// 	return ctrl.Result{}, err
	// }
	time.Sleep(20 * time.Second)
	fmt.Println("deployment name: ", deployment.ObjectMeta.Name)
	fmt.Println("Entered attr: ", instance.Spec.Image)

	//r.Recorder.Event(&instance, corev1.EventTypeNormal, "ReconcileComplete", "Reconciliation complete for Hind")

	return ctrl.Result{}, nil //ctrl.Result{RequeueAfter: time.Duration(60 * time.Second)}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *HindReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&apiv1alpha1.Hind{}).
		// Owns(&appsv1.Deployment{}).
		Complete(r)
}

// func (r *HindReconciler) SetupWithManager(mgr ctrl.Manager) error {
// 	return ctrl.NewControllerManagedBy(mgr).
// 		For(&apiv1alpha1.Hind{}).
// 		Owns(&appsv1.Deployment{}).
// 		// WithEventFilter(predicate.Funcs{
// 		// 	UpdateFunc: func(e event.UpdateEvent) bool {

// 		// 		fmt.Println("Update event triggered")
// 		// 		return false
// 		// 	},
// 		// 	CreateFunc: func(e event.CreateEvent) bool {
// 		// 		fmt.Println("Create event triggered")
// 		// 		return true
// 		// 	},
// 		// 	DeleteFunc: func(e event.DeleteEvent) bool {
// 		// 		fmt.Println("Delete event triggered")
// 		// 		return true
// 		// 	},
// 		// }).
// 		Complete(r)
// }
