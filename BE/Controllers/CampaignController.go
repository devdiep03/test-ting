package Controllers

import (
	"net/http"
	"strconv"
	"wan-api-kol-event/Const"
	"wan-api-kol-event/Logic"
	"wan-api-kol-event/ViewModels"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetKolsController(context *gin.Context) {
	var KolsVM ViewModels.KolViewModel
	var guid = uuid.New().String()

	// * Get Kols from the database based on the range of pageIndex and pageSize
	// * TODO: Implement the logic to get parameters from the request
	// ? If parameter passed in the request is not valid, return the response with HTTP Status Bad Request (400)
	// @params: pageIndex
	// @params: pageSize

	// Parse pageIndex from query parameters, default to 1
	pageIndexStr := context.DefaultQuery("pageIndex", "1")
	pageIndex, err := strconv.ParseInt(pageIndexStr, 10, 64)
	if err != nil || pageIndex < 1 {
		KolsVM.Result = Const.UnSuccess
		KolsVM.ErrorMessage = "Invalid pageIndex parameter"
		KolsVM.Guid = guid
		context.JSON(http.StatusBadRequest, KolsVM)
		return
	}

	// Parse pageSize from query parameters, default to 100
	pageSizeStr := context.DefaultQuery("pageSize", "100")
	pageSize, err := strconv.ParseInt(pageSizeStr, 10, 64)
	if err != nil || pageSize < 1 {
		KolsVM.Result = Const.UnSuccess
		KolsVM.ErrorMessage = "Invalid pageSize parameter"
		KolsVM.Guid = guid
		context.JSON(http.StatusBadRequest, KolsVM)
		return
	}

	// * Perform Logic Here
	// ! Pass the parameters to the Logic Layer
	kols, totalCount, error := Logic.GetKolLogic(pageIndex, pageSize)
	if error != nil {
		KolsVM.Result = Const.UnSuccess
		KolsVM.ErrorMessage = error.Error()
		KolsVM.PageIndex = pageIndex
		KolsVM.PageSize = pageSize
		KolsVM.Guid = guid
		context.JSON(http.StatusInternalServerError, KolsVM)
		return
	}

	// * Return the response after the logic is executed
	// ? If the logic is successful, return the response with HTTP Status OK (200)
	KolsVM.Result = Const.Success
	KolsVM.ErrorMessage = ""
	KolsVM.PageIndex = pageIndex
	KolsVM.PageSize = pageSize
	KolsVM.Guid = guid
	KolsVM.KolInformation = kols
	KolsVM.TotalCount = totalCount
	context.JSON(http.StatusOK, KolsVM)
}
