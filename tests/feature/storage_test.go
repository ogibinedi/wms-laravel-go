package feature_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/modules/catalog"
	"app/modules/outbound"
	"app/modules/shipping"
	"app/tests"
)

func TestProductImageUploadReplaceDeleteAndRBAC(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	prod := client.Create(factories.Product, func(p *catalog.Product) {
		p.Name = "Camera Tripod"
		p.SKU = "TRP-001"
	})

	showURL := fmt.Sprintf("/products/%d", prod.ID)
	imgURL := fmt.Sprintf("/products/%d/image", prod.ID)

	// Missing photo returns 404.
	client.Get(imgURL).AssertStatus(http.StatusNotFound)

	// Non-image upload rejected by validation without storing a file.
	client.From(showURL).
		Upload(imgURL, nil, webtest.File{
			Field:   "image",
			Name:    "notes.txt",
			Content: []byte("plain text is not an image"),
		}).
		AssertRedirectBackWithErrors("image")

	// Valid PNG upload succeeds and serves via DiskFile.
	client.From(showURL).
		Upload(imgURL, nil, webtest.FakeImage("image", "tripod.png", 16, 16)).
		AssertRedirect(showURL)

	updated, err := model.Find[catalog.Product](ctx, prod.ID)
	if err != nil || updated.ImagePath == nil || *updated.ImagePath == "" {
		t.Fatalf("expected image_path to be persisted, got %+v (err=%v)", updated, err)
	}
	firstPath := *updated.ImagePath
	client.Disk("local").AssertExists(firstPath)

	imgRes := client.Get(imgURL).AssertOK()
	if ct := imgRes.Header.Get("Content-Type"); !strings.HasPrefix(ct, "image/") {
		t.Fatalf("expected image/* Content-Type, got %q", ct)
	}

	// Replacing with a second photo deletes the first file cleanly.
	client.From(showURL).
		Upload(imgURL, nil, webtest.FakeImage("image", "tripod-v2.png", 20, 20)).
		AssertRedirect(showURL)

	replaced, err := model.Find[catalog.Product](ctx, prod.ID)
	if err != nil || replaced.ImagePath == nil || *replaced.ImagePath == "" {
		t.Fatalf("expected updated image_path, got %+v (err=%v)", replaced, err)
	}
	secondPath := *replaced.ImagePath
	if secondPath == firstPath {
		t.Fatalf("expected a new stored filename, got same %q", secondPath)
	}
	client.Disk("local").AssertMissing(firstPath)
	client.Disk("local").AssertExists(secondPath)

	// Deleting photo removes file from disk and clears image_path.
	client.Delete(imgURL).AssertRedirect(showURL)
	client.Disk("local").AssertMissing(secondPath)
	client.Get(imgURL).AssertStatus(http.StatusNotFound)

	// Non-inbound role cannot upload or delete product photo.
	picker := client.Create(factories.User, func(u *models.User) {
		u.Email = "picker-img@wms.test"
		u.Role = models.RolePicker
	})
	pickerClient := client.ActingAs(&picker)
	pickerClient.Upload(imgURL, nil, webtest.FakeImage("image", "x.png", 8, 8)).AssertStatus(http.StatusForbidden)
	pickerClient.Delete(imgURL).AssertStatus(http.StatusForbidden)
}

func TestShipmentPodPhotoLifecycleAndRBAC(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	ctx := client.Context()

	courier := client.Create(factories.Courier, func(c *shipping.Courier) {
		c.Code = "POD-EXP"
		c.Name = "POD Express"
		c.IsActive = true
	})
	ord := client.Create(factories.OutboundOrder, func(o *outbound.OutboundOrder) {
		o.OrderNumber = "OUT-POD-001"
		o.CustomerName = "Toko Pod"
		o.Status = outbound.StatusReadyToShip
	})
	sh := shipping.Shipment{
		ShipmentNumber:  "SHP-POD-001",
		OutboundOrderID: ord.ID,
		CourierID:       courier.ID,
		Status:          shipping.StatusDispatched,
		Version:         1,
		ColliCount:      1,
	}
	if err := model.Create(ctx, &sh); err != nil {
		t.Fatal(err)
	}

	showURL := fmt.Sprintf("/shipping/%d", sh.ID)
	podURL := fmt.Sprintf("/shipping/%d/pod", sh.ID)

	client.Get(podURL).AssertStatus(http.StatusNotFound)

	client.From(showURL).
		Upload(podURL, nil, webtest.FakeImage("photo", "pod.png", 24, 24)).
		AssertRedirect(showURL)

	updated, err := model.Find[shipping.Shipment](ctx, sh.ID)
	if err != nil || updated.PodImagePath == nil || *updated.PodImagePath == "" {
		t.Fatalf("expected pod_image_path to be persisted, got %+v (err=%v)", updated, err)
	}
	firstPod := *updated.PodImagePath
	client.Disk("local").AssertExists(firstPod)
	client.Get(podURL).AssertOK()

	// Replace POD photo removes old file.
	client.From(showURL).
		Upload(podURL, nil, webtest.FakeImage("photo", "pod2.png", 24, 24)).
		AssertRedirect(showURL)

	replaced, err := model.Find[shipping.Shipment](ctx, sh.ID)
	if err != nil || replaced.PodImagePath == nil || *replaced.PodImagePath == "" {
		t.Fatalf("expected replaced pod_image_path, got %+v (err=%v)", replaced, err)
	}
	client.Disk("local").AssertMissing(firstPod)
	client.Disk("local").AssertExists(*replaced.PodImagePath)

	// Delete POD removes file and returns 404 on view.
	client.Delete(podURL).AssertRedirect(showURL)
	client.Disk("local").AssertMissing(*replaced.PodImagePath)
	client.Get(podURL).AssertStatus(http.StatusNotFound)

	// Non-shipping role gets 403.
	inboundUser := client.Create(factories.User, func(u *models.User) {
		u.Email = "inb-pod@wms.test"
		u.Role = models.RoleInbound
	})
	inboundClient := client.ActingAs(&inboundUser)
	inboundClient.Get(podURL).AssertStatus(http.StatusForbidden)
	inboundClient.Upload(podURL, nil, webtest.FakeImage("photo", "x.png", 8, 8)).AssertStatus(http.StatusForbidden)
	inboundClient.Delete(podURL).AssertStatus(http.StatusForbidden)
}
